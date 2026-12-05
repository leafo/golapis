package golapis

/*
#cgo CFLAGS: -I../luajit/src

#include "../luajit/src/lua.h"
#include "../luajit/src/lauxlib.h"
#include "../luajit/src/lualib.h"
#include "../luajit/src/luajit.h"
#include "lua_helpers.h"
#include <stdlib.h>
#include <stdio.h>

static const char* get_luajit_version() {
    return LUAJIT_VERSION;
}

static int panic_handler(lua_State *L) {
    // Building the traceback allocates, and a failed allocation lands back
    // here on the same thread
    static __thread int reentered = 0;
    const char *msg = lua_tostring(L, -1);
    if (msg == NULL) {
        fprintf(stderr, "PANIC: unprotected error in call to Lua API (error object is a %s value)\n", luaL_typename(L, -1));
    } else {
        fprintf(stderr, "PANIC: unprotected error in call to Lua API (%s)\n", msg);
    }
    if (!reentered) {
        reentered = 1;
        luaL_traceback(L, L, NULL, 0);
        fprintf(stderr, "%s\n", lua_tostring(L, -1));
    }
    return 0;
}

static lua_State* new_lua_state() {
    lua_State *L = luaL_newstate();
    if (L) {
        lua_atpanic(L, panic_handler);
        luaL_openlibs(L);
    }
    return L;
}

static int load_lua_file(lua_State *L, const char *filename) {
    int result = luaL_loadfile(L, filename);
    fflush(stdout);
    return result;
}

static void pop_stack(lua_State *L, int n) {
    lua_pop(L, n);
}

static void flush_stdout() {
    fflush(stdout);
}

*/
import "C"
import (
	"bytes"
	"container/list"
	"crypto/x509"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

//go:embed moonscript_bootstrap.lua
var moonscriptBootstrap string

// LuaJITVersion returns the version string of the embedded LuaJIT library
func LuaJITVersion() string {
	return C.GoString(C.get_luajit_version())
}

// GolapisLuaState represents a Lua state with golapis functions initialized
type GolapisLuaState struct {
	luaState      *C.lua_State
	pinner        runtime.Pinner // keeps gls addressable from exdata, see registry.go
	threadList    *LuaThread     // live threads, intrusive list; event loop only
	golapisRef    C.int          // registry reference to golapis table
	entrypointRef C.int          // registry reference to loaded entrypoint function (0 = not set)
	outputBuffer  *bytes.Buffer
	outputWriter  io.Writer
	// Note: sends from the event loop goroutine can block if this buffer is full;
	// use a non-blocking send with a goroutine fallback in that case.
	eventChan chan *StateEvent // all operations go through this channel
	running   bool             // is event loop running?
	threadWg  sync.WaitGroup   // tracks active threads for Wait()
	stopping  atomic.Bool      // true when event loop is stopping
	exiting   atomic.Bool      // golapis.worker.exiting(): graceful shutdown has begun
	// Admission: a request event is enqueued under admitMu.RLock, and Stop
	// closes admission under the write lock before queueing its stop event.
	// So every admitted event sits ahead of the stop event and is answered
	// by the loop; nothing can linger in the queue for a later Start.
	admitMu     sync.RWMutex
	admitClosed bool // no event loop is accepting work; guarded by admitMu

	// Timer tracking
	pendingTimers map[*PendingTimer]struct{} // set of pending timers
	runningTimers int                        // timer callbacks currently running
	timerMu       sync.Mutex                 // protects pendingTimers
	timerSched    *timerScheduler            // heap-backed timer scheduler

	// TCP connection pool registry (per-state, keyed by host:port or custom name)
	tcpPoolsMu sync.Mutex
	tcpPools   map[string]*tcpPool

	sslTrustedCerts *x509.CertPool // ssl_verify roots; nil means system roots
	tcpPoolsClosed  bool           // set during drain; rejects new inserts

	httpMux *http.ServeMux // HTTP mux for internal routing (used by location.capture)

	hijacked hijackedConns // connections taken over by req.socket(true)

	freeCoroutines []pooledCoroutine // reset entry/timer coroutines, see coroutine_pool.go

	// Semaphores with units to hand out; drained by the event loop after
	// each event (the equivalent of ngx_lua posting the sema handler)
	readySemaphores []*Semaphore
}

// PendingTimer represents a scheduled timer waiting to fire
// The coroutine is created when the timer is initially scheduled so that the
// arguments can be passed directly without having to serialize them through
// go.
type PendingTimer struct {
	State      *GolapisLuaState // parent state
	CoRef      C.int            // registry ref to coroutine (prevents GC)
	Co         *C.lua_State     // the coroutine pointer
	schedEntry *scheduledEntry  // heap entry while queued
	fired      atomic.Bool      // true once a callback event has been claimed
}

// claim marks the timer as fired/cancelled so only one event can be queued.
func (t *PendingTimer) claim() bool {
	return t.fired.CompareAndSwap(false, true)
}

// StateEventType represents the type of event sent to the state's event loop
type StateEventType int

const (
	EventRunFile StateEventType = iota
	EventRunString
	EventRunEntryPoint // run the loaded entrypoint
	EventResumeThread  // async operation completed
	EventTimerFire     // timer expired, execute callback
	EventStop          // shutdown the event loop
)

// StateEvent represents an operation to be performed on the Lua state
type StateEvent struct {
	Type StateEventType

	// Phase reported by golapis.get_phase() for the thread this event
	// starts; "" means the default for the event
	Phase string

	// For RunFile/RunString
	Filename     string
	Code         string
	OutputWriter io.Writer       // output destination for this request (e.g., http.ResponseWriter)
	Request      *GolapisRequest // Request context for this event (nil in CLI mode)

	// For ResumeThread (async completion)
	Thread       *LuaThread
	Co           *coCtx // coroutine that issued the async op; captured at issue time, never nil
	ResumeValues []interface{}
	OnResume     func(event *StateEvent) // Called on main thread before resuming Lua (for state mutation)
	Stale        bool                    // set before OnResume when the coroutine is gone; discard results, only reset state

	// For EventTimerFire
	Timer     *PendingTimer // timer that fired
	Premature bool          // true if timer was cancelled early (shutdown)

	// Response channel - caller blocks on this
	Response chan *StateResponse
}

// StateResponse represents the result of a state operation
type StateResponse struct {
	Error  error
	Output string
	Thread *LuaThread // The completed thread (for accessing request context, headers, etc.)
}

// NewGolapisLuaState creates a new Lua state and initializes it with golapis functions
func NewGolapisLuaState() *GolapisLuaState {
	L := C.new_lua_state()
	if L == nil {
		return nil
	}
	gls := &GolapisLuaState{
		luaState:      L,
		outputBuffer:  &bytes.Buffer{},
		outputWriter:  os.Stdout,
		eventChan:     make(chan *StateEvent, 100), // buffered channel for events
		admitClosed:   true,                        // nothing runs until Start
		pendingTimers: make(map[*PendingTimer]struct{}),
		tcpPools:      make(map[string]*tcpPool),
	}
	gls.registerState()
	gls.SetupGolapis()
	gls.SetWorkerInfo(0, 1)
	return gls
}

// Close closes the Lua state and frees its resources
func (gls *GolapisLuaState) Close() {
	if gls.running {
		gls.Stop()
	} else if gls.timerSched != nil {
		gls.timerSched.stopAndWait()
		gls.timerSched = nil
	}
	gls.drainTCPPools()
	if gls.luaState != nil {
		// Release the golapis table reference
		if gls.golapisRef != 0 {
			C.luaL_unref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.golapisRef)
			gls.golapisRef = 0
		}
		// Release the entrypoint reference
		if gls.entrypointRef != 0 {
			C.luaL_unref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.entrypointRef)
			gls.entrypointRef = 0
		}
		gls.unregisterState()
		C.lua_close(gls.luaState)
		C.flush_stdout() // Go exit doesn't flush C stdout buffers
		gls.luaState = nil
	}
}

// SetOutputWriter sets the output writer for golapis.print function
func (gls *GolapisLuaState) SetOutputWriter(w io.Writer) {
	gls.outputWriter = w
}

// GetOutput returns the current contents of the output buffer
func (gls *GolapisLuaState) GetOutput() string {
	return gls.outputBuffer.String()
}

// ClearOutput clears the output buffer
func (gls *GolapisLuaState) ClearOutput() {
	gls.outputBuffer.Reset()
}

// GetLuaMemoryKB returns the current Lua memory usage in kilobytes
func (gls *GolapisLuaState) GetLuaMemoryKB() int {
	return int(C.lua_gc_wrapper(gls.luaState, C.LUA_GCCOUNT, 0))
}

// ForceLuaGC triggers a full garbage collection cycle in the Lua state
func (gls *GolapisLuaState) ForceLuaGC() {
	C.lua_gc_wrapper(gls.luaState, C.LUA_GCCOLLECT, 0)
}

// Start launches the event loop goroutine
func (gls *GolapisLuaState) Start() {
	gls.stopping.Store(false)
	gls.exiting.Store(false)
	gls.tcpPoolsMu.Lock()
	gls.tcpPoolsClosed = false
	gls.tcpPoolsMu.Unlock()
	gls.hijacked.reset()
	gls.timerSched = newTimerScheduler(gls)
	gls.timerSched.start()
	gls.running = true
	go gls.eventLoop()
	gls.admitMu.Lock()
	gls.admitClosed = false
	gls.admitMu.Unlock()
}

// ErrStateStopped is returned to a caller whose request arrived while no
// event loop was accepting work.
var ErrStateStopped = errors.New("lua state stopped")

// submit queues a request-style event and waits for the loop's answer.
// Returns ErrStateStopped without queueing if the state is not running.
func (gls *GolapisLuaState) submit(event *StateEvent) *StateResponse {
	resp := make(chan *StateResponse, 1)
	event.Response = resp
	gls.admitMu.RLock()
	if gls.admitClosed {
		gls.admitMu.RUnlock()
		return &StateResponse{Error: ErrStateStopped}
	}
	gls.eventChan <- event
	gls.admitMu.RUnlock()
	return <-resp
}

// Stop shuts down the event loop, cleaning up timers without firing callbacks
func (gls *GolapisLuaState) Stop() {
	if !gls.running {
		return
	}
	// Hard stop: clean up timers without firing callbacks
	gls.exiting.Store(true)
	gls.stopping.Store(true)
	gls.admitMu.Lock()
	gls.admitClosed = true
	gls.admitMu.Unlock()
	// The scheduler stays assigned: the loop may be reading it right now
	if gls.timerSched != nil {
		gls.timerSched.stopAndWait()
	}
	gls.CancelAllTimers()
	gls.drainTCPPools()
	gls.CloseHijackedConns()

	resp := make(chan *StateResponse, 1)
	gls.eventChan <- &StateEvent{
		Type:     EventStop,
		Response: resp,
	}
	<-resp
}

// drainTCPPools claims and closes every pooled TCP connection in this state.
// Sets tcpPoolsClosed so any in-flight setkeepalive will reject. Watcher
// goroutines that are still inside Read wake via SetReadDeadline, lose the
// CAS to this drain, and exit silently. Watchers that already won the CAS
// on their entry before drain runs are left alone to clean up their own
// list element via removeFromList — using list.Init() here would leave them
// holding stale Element pointers and corrupt the list length on their Remove.
func (gls *GolapisLuaState) drainTCPPools() {
	gls.tcpPoolsMu.Lock()
	gls.tcpPoolsClosed = true
	var toClose []*tcpPoolEntry
	for _, p := range gls.tcpPools {
		var next *list.Element
		for elem := p.list.Front(); elem != nil; elem = next {
			next = elem.Next()
			e := elem.Value.(*tcpPoolEntry)
			if atomic.CompareAndSwapInt32(&e.state, tcpEntryAvailable, tcpEntryClaimed) {
				p.list.Remove(elem)
				e.listElem = nil
				toClose = append(toClose, e)
			}
		}
	}
	gls.tcpPoolsMu.Unlock()

	// Close outside the lock — Close can block on TCP teardown.
	for _, e := range toClose {
		closePoolEntry(e)
	}
}

// Wait blocks until all active threads have completed execution
func (gls *GolapisLuaState) Wait() {
	gls.threadWg.Wait()
}

// RunFile sends a request to execute a Lua file.
// The args are passed to the chunk and become available as ... in the script.
func (gls *GolapisLuaState) RunFile(filename string, args []string) error {
	// Convert args to []interface{} for ResumeValues
	var initArgs []interface{}
	for _, arg := range args {
		initArgs = append(initArgs, arg)
	}

	return gls.submit(&StateEvent{
		Type:         EventRunFile,
		Filename:     filename,
		ResumeValues: initArgs,
	}).Error
}

// RunString sends a request to execute a Lua code string
func (gls *GolapisLuaState) RunString(code string) error {
	return gls.submit(&StateEvent{
		Type: EventRunString,
		Code: code,
	}).Error
}

// RunEntryPoint executes the loaded entry point with optional arguments.
// Arguments are passed to the Lua chunk and become available as ... in the script.
// Use LoadEntryPoint to compile the code first.
func (gls *GolapisLuaState) RunEntryPoint(args ...interface{}) error {
	return gls.submit(&StateEvent{
		Type:         EventRunEntryPoint,
		ResumeValues: args,
	}).Error
}

// RequireModule executes require("name") to load a module
func (gls *GolapisLuaState) RequireModule(name string) error {
	return gls.RunString(fmt.Sprintf("require(%q)", name))
}

// eventLoop is the main event loop that processes all state operations
func (gls *GolapisLuaState) eventLoop() {
	for event := range gls.eventChan {
		var resp *StateResponse

		switch event.Type {
		case EventRunFile:
			resp = gls.handleRunFile(event)
		case EventRunString:
			resp = gls.handleRunString(event)
		case EventRunEntryPoint:
			resp = gls.handleRunEntryPoint(event)
		case EventResumeThread:
			resp = gls.handleResumeThread(event)
		case EventTimerFire:
			gls.handleTimerFire(event)
		case EventStop:
			gls.running = false
			// End end and cleanup the pending timers
			gls.timerMu.Lock()
			for timer := range gls.pendingTimers {
				C.luaL_unref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, timer.CoRef)
				gls.threadWg.Done()
			}
			gls.pendingTimers = make(map[*PendingTimer]struct{})
			gls.timerMu.Unlock()

			// Finalize threads still parked on async operations (e.g. a raw
			// socket read whose connection Stop just closed): their resume
			// events may still be queued behind this one and will never be
			// processed, so answer their callers and release them here.
			live := gls.liveThreads()
			for _, thread := range live {
				if thread.responseChan != nil {
					thread.responseChan <- &StateResponse{Error: ErrStateStopped}
				}
				thread.close()
			}

			if event.Response != nil {
				event.Response <- &StateResponse{}
			}
			return
		}

		// If resp is nil, the handler took ownership of the response channel
		// (e.g., thread is still running and will send response when done)
		if resp != nil && event.Response != nil {
			event.Response <- resp
		}

		gls.runSemaphoreHandlers()
	}
}

// handleRunFile executes a Lua file (internal, called by event loop)
// Returns nil if thread is still running (response will be sent later via thread.responseChan)
func (gls *GolapisLuaState) handleRunFile(event *StateEvent) *StateResponse {
	if err := gls.loadFile(event.Filename); err != nil {
		return &StateResponse{Error: err}
	}

	thread, err := gls.newThread()
	if err != nil {
		return &StateResponse{Error: err}
	}

	// Store the response channel, output writer, and request context on the thread
	thread.responseChan = event.Response
	thread.outputWriter = event.OutputWriter
	thread.setRequest(event.Request)
	thread.phase = event.Phase

	if err := thread.resume(event.ResumeValues); err != nil {
		thread.close()
		return &StateResponse{Error: err}
	}

	// If thread is dead or exited, clean up and respond immediately
	if thread.status == ThreadDead || thread.status == ThreadExited {
		thread.close()
		return &StateResponse{Thread: thread}
	}

	// Thread yielded - don't respond yet, response will be sent when thread completes
	// Return nil to signal that event loop should NOT send response
	return nil
}

// handleRunEntryPoint executes the loaded entrypoint function (internal, called by event loop)
// Returns nil if thread is still running (response will be sent later via thread.responseChan)
func (gls *GolapisLuaState) handleRunEntryPoint(event *StateEvent) *StateResponse {
	if gls.entrypointRef == 0 {
		return &StateResponse{Error: errors.New("no entrypoint loaded")}
	}

	// Retrieve loaded entrypoint from registry
	C.lua_rawgeti_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.entrypointRef)

	thread, err := gls.newThread()
	if err != nil {
		return &StateResponse{Error: err}
	}

	// Store the response channel, output writer, and request context on the thread
	thread.responseChan = event.Response
	thread.outputWriter = event.OutputWriter
	thread.setRequest(event.Request)
	thread.phase = event.Phase

	if err := thread.resume(event.ResumeValues); err != nil {
		thread.close()
		return &StateResponse{Error: err}
	}

	// If thread is dead or exited, clean up and respond immediately
	if thread.status == ThreadDead || thread.status == ThreadExited {
		thread.close()
		return &StateResponse{Thread: thread}
	}

	// Thread yielded - don't respond yet, response will be sent when thread completes
	// Return nil to signal that event loop should NOT send response
	return nil
}

// handleRunString executes a Lua code string (internal, called by event loop)
func (gls *GolapisLuaState) handleRunString(event *StateEvent) *StateResponse {
	if err := gls.loadString(event.Code); err != nil {
		return &StateResponse{Error: err}
	}

	thread, err := gls.newThread()
	if err != nil {
		return &StateResponse{Error: err}
	}

	// Store the response channel, output writer, and request context on the thread
	thread.responseChan = event.Response
	thread.outputWriter = event.OutputWriter
	thread.setRequest(event.Request)
	thread.phase = event.Phase

	if err := thread.resume(nil); err != nil {
		thread.close()
		return &StateResponse{Error: err}
	}

	// If thread is dead or exited, clean up and respond immediately
	if thread.status == ThreadDead || thread.status == ThreadExited {
		thread.close()
		return &StateResponse{Thread: thread}
	}

	// Thread yielded - don't respond yet, response will be sent when thread completes
	// Return nil to signal that event loop should NOT send response
	return nil
}

// handleResumeThread resumes a thread after an async operation completes
// Returns nil because response is sent via thread.responseChan
func (gls *GolapisLuaState) handleResumeThread(event *StateEvent) *StateResponse {
	thread := event.Thread

	// The event is stale if the issuing coroutine is no longer parked on an
	// async op: the thread was finalized by Stop(), the coroutine was
	// killed, or it isn't registered on this thread anymore. The async
	// completion may still arrive after any of those.
	coctx := event.Co
	switch {
	case coctx == nil:
		log.Printf("golapis: resume event without a coroutine dropped (thread %p)", thread)
		event.Stale = true
	case thread.co == nil:
		event.Stale = true
	case thread.getCoCtx(coctx.co) != coctx || !coctx.asyncPending:
		event.Stale = true
	}

	// Execute callback on main thread before resuming Lua. It runs for
	// stale events too, so Go-side state (socket busy flags) gets reset;
	// callbacks check event.Stale before committing results.
	if event.OnResume != nil {
		event.OnResume(event)
	}

	if event.Stale {
		if debugEnabled {
			debugLog("handleResumeThread: ignoring stale resume for coroutine %p on thread %p", coctx, thread)
		}
		return nil
	}

	coctx.asyncPending = false
	coctx.pendingIO = nil
	thread.curCo = coctx

	if err := thread.resume(event.ResumeValues); err != nil {
		// Send error to the original caller
		if thread.responseChan != nil {
			thread.responseChan <- &StateResponse{Error: err}
		}
		thread.close()
		return nil
	}

	if thread.status == ThreadDead || thread.status == ThreadExited {
		// Thread completed or exited - send success to the original caller
		if thread.responseChan != nil {
			thread.responseChan <- &StateResponse{Thread: thread}
		}
		thread.close()
	}

	// Response sent via thread.responseChan, not through event.Response
	return nil
}

// handleTimerFire executes a timer callback in a new thread context
func (gls *GolapisLuaState) handleTimerFire(event *StateEvent) {
	timer := event.Timer

	if gls.stopping.Load() {
		gls.discardTimer(timer)
		return
	}

	// Remove timer from pending set
	gls.timerMu.Lock()
	delete(gls.pendingTimers, timer)
	gls.timerMu.Unlock()

	co := timer.Co

	// Push premature flag as first argument
	if event.Premature {
		C.lua_pushboolean(co, 1)
	} else {
		C.lua_pushboolean(co, 0)
	}

	// Move premature flag to position 2 (after the callback function at position 1)
	// Stack before: [callback, arg1, arg2, ..., premature]
	// Stack after:  [callback, premature, arg1, arg2, ...]
	C.lua_insert_wrapper(co, 2)

	// Count args: total stack minus the callback function
	nargs := C.lua_gettop(co) - 1

	// Create context table for this timer thread
	C.lua_newtable_wrapper(gls.luaState)
	ctxRef := C.luaL_ref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX)

	// Create LuaThread wrapper for the coroutine
	// Note: threadWg was already incremented when timer was scheduled in golapis_timer_at
	thread := &LuaThread{
		state:    gls,
		co:       co,
		status:   ThreadCreated,
		coRef:    timer.CoRef,
		ctxRef:   ctxRef,
		timerRun: true,
	}

	gls.timerMu.Lock()
	gls.runningTimers++
	gls.timerMu.Unlock()

	thread.coCtxByState = make(map[*C.lua_State]*coCtx)
	entry := &coCtx{
		co:     co,
		status: coSuspended,
		thread: thread,
	}
	thread.entryCo = entry
	thread.curCo = entry
	thread.coCtxByState[co] = entry
	gls.trackThread(thread)
	thread.bindCoroutine(co)

	if debugEnabled {
		debugLog("handleTimerFire: co=%p premature=%v nargs=%d", co, event.Premature, nargs)
	}

	if err := thread.resumeWithArgCount(int(nargs)); err != nil {
		if debugEnabled {
			debugLog("handleTimerFire: co=%p error: %s", co, err)
		}
		fmt.Printf("timer callback error: %s\n", err)
		thread.close()
		return
	}

	switch thread.status {
	case ThreadDead, ThreadExited:
		if debugEnabled {
			debugLog("handleTimerFire: co=%p completed", co)
		}
		thread.close()
	case ThreadYielded:
		if debugEnabled {
			debugLog("handleTimerFire: co=%p yielded", co)
		}
		// Thread will be resumed later via EventResumeThread
	}

	// Coroutine registry reference is released in thread.close() after completion.
}

// CancelAllTimers cancels all pending timers, triggering them with premature=true
// unless the state is stopping.
func (gls *GolapisLuaState) CancelAllTimers() {
	if gls.stopping.Load() || gls.timerSched == nil || gls.timerSched.stopped.Load() {
		return
	}
	gls.timerSched.cancelPendingTimers()
}

func (gls *GolapisLuaState) enqueueTimerFire(timer *PendingTimer, premature bool) {
	gls.enqueueEvent(&StateEvent{
		Type:      EventTimerFire,
		Timer:     timer,
		Premature: premature,
	})
}

func (gls *GolapisLuaState) enqueueEvent(event *StateEvent) {
	gls.eventChan <- event
}

func (gls *GolapisLuaState) discardTimer(timer *PendingTimer) {
	gls.timerMu.Lock()
	if _, ok := gls.pendingTimers[timer]; ok {
		delete(gls.pendingTimers, timer)
		gls.timerMu.Unlock()
		C.luaL_unref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, timer.CoRef)
		gls.threadWg.Done()
		return
	}
	gls.timerMu.Unlock()
}

// loadString loads a Lua code string onto the stack, but doesn't execute it (internal)
func (gls *GolapisLuaState) loadString(code string) error {
	ccode := C.CString(code)
	defer C.free(unsafe.Pointer(ccode))

	result := C.luaL_loadstring(gls.luaState, ccode)
	if result != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.pop_stack(gls.luaState, 1)
		return errors.New(errMsg)
	}
	return nil
}

// loadFile loads a Lua file onto the stack, but doesn't execute it (internal)
// For .moon files, it uses the MoonScript bootstrap to compile them first.
func (gls *GolapisLuaState) loadFile(filename string) error {
	if strings.HasSuffix(filename, ".moon") {
		return gls.loadMoonFile(filename)
	}

	cfilename := C.CString(filename)
	defer C.free(unsafe.Pointer(cfilename))

	result := C.load_lua_file(gls.luaState, cfilename)
	if result != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.pop_stack(gls.luaState, 1)
		return errors.New(errMsg)
	}
	return nil
}

// loadMoonFile loads a MoonScript file by running the bootstrap that compiles it.
// The compiled function is left on the stack, same as loadFile.
func (gls *GolapisLuaState) loadMoonFile(filename string) error {
	// Load the bootstrap code
	ccode := C.CString(moonscriptBootstrap)
	defer C.free(unsafe.Pointer(ccode))

	result := C.luaL_loadstring(gls.luaState, ccode)
	if result != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.pop_stack(gls.luaState, 1)
		return fmt.Errorf("failed to load moonscript bootstrap: %s", errMsg)
	}

	// Push filename as argument to the bootstrap
	cfilename := C.CString(filename)
	defer C.free(unsafe.Pointer(cfilename))
	C.lua_pushstring(gls.luaState, cfilename)

	// Call bootstrap with 1 arg, 1 return value (the compiled function)
	result = C.lua_pcall(gls.luaState, 1, 1, 0)
	if result != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.pop_stack(gls.luaState, 1)
		return errors.New(errMsg)
	}

	// Stack now has compiled function, ready for newThread()
	return nil
}

// storeEntryPoint stores the function on top of the stack as the entrypoint.
// Assumes a compiled function is already on the stack.
func (gls *GolapisLuaState) storeEntryPoint() {
	if gls.entrypointRef != 0 {
		C.luaL_unref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.entrypointRef)
		gls.entrypointRef = 0
	}
	gls.entrypointRef = C.luaL_ref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX)
}

// LoadEntryPoint loads an EntryPoint (file or code string) and stores the compiled function in the registry.
func (gls *GolapisLuaState) LoadEntryPoint(entry EntryPoint) error {
	return entry.load(gls)
}

// SetWorkerInfo records this state's worker id (0-based) and the worker
// count for golapis.worker.id() and golapis.worker.count(). Must be called
// before Start.
func (gls *GolapisLuaState) SetWorkerInfo(id, count int) {
	L := gls.luaState
	C.lua_rawgeti_wrapper(L, C.LUA_REGISTRYINDEX, gls.golapisRef)
	for name, v := range map[string]int{"_worker_id": id, "_worker_count": count, "_worker_pid": os.Getpid()} {
		cname := C.CString(name)
		C.lua_pushinteger(L, C.lua_Integer(v))
		C.lua_setfield_wrapper(L, -2, cname)
		C.free(unsafe.Pointer(cname))
	}
	C.lua_pop_wrapper(L, 1)
}

// SetupNgxAlias sets the global "ngx" to the golapis table for nginx-lua compatibility
func (gls *GolapisLuaState) SetupNgxAlias() {
	// Push golapis table from registry
	C.lua_rawgeti_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.golapisRef)
	// Set as global "ngx"
	cname := C.CString("ngx")
	defer C.free(unsafe.Pointer(cname))
	C.lua_setglobal_wrapper(gls.luaState, cname)
}
