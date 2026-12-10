package golapis

/*
#include "lua_helpers.h"

// Forward declaration for Go functions
extern int golapis_sleep(lua_State *L, int yieldable);
extern int golapis_http_request(lua_State *L, int yieldable);
extern int golapis_http_request_internal(lua_State *L, int yieldable);
extern int golapis_print(lua_State *L);
extern int golapis_say(lua_State *L);
extern int golapis_log(lua_State *L);
extern int golapis_req_get_uri_args(lua_State *L);
extern int golapis_req_get_headers(lua_State *L);
extern int golapis_req_headers_index(lua_State *L);
extern int golapis_req_read_body(lua_State *L, int yieldable);
extern int golapis_req_get_body_data(lua_State *L);
extern int golapis_req_get_post_args(lua_State *L);
extern int golapis_timer_at(lua_State *L);
extern int golapis_worker_exiting(lua_State *L);
extern int golapis_timer_pending_count(lua_State *L);
extern int golapis_timer_running_count(lua_State *L);
extern int golapis_debug_cancel_timers(lua_State *L);
extern int golapis_debug_pending_timer_count(lua_State *L);
extern int golapis_var_index(lua_State *L);
extern int golapis_header_index(lua_State *L);
extern int golapis_header_newindex(lua_State *L);
extern int golapis_now(lua_State *L);
extern int golapis_today(lua_State *L);
extern int golapis_localtime(lua_State *L);
extern int golapis_utctime(lua_State *L);
extern int golapis_http_time(lua_State *L);
extern int golapis_cookie_time(lua_State *L);
extern int golapis_parse_http_time(lua_State *L);
extern int golapis_decode_args(lua_State *L);
extern int golapis_req_get_method(lua_State *L);
extern int golapis_time(lua_State *L);
extern int golapis_req_start_time(lua_State *L);
extern int golapis_req_http_version(lua_State *L);
extern int golapis_req_socket(lua_State *L);
extern int golapis_send_headers(lua_State *L);
extern int golapis_flush(lua_State *L);
extern int golapis_headers_sent_get(lua_State *L);
extern int golapis_escape_uri(lua_State *L);
extern int golapis_unescape_uri(lua_State *L);
extern int golapis_redirect(lua_State *L, int yieldable);
extern int golapis_req_set_header(lua_State *L);
extern int golapis_status_get(lua_State *L);
extern int golapis_status_set(lua_State *L);
extern int golapis_md5(lua_State *L);
extern int golapis_md5_bin(lua_State *L);
extern int golapis_sha1_bin(lua_State *L);
extern int golapis_hmac_sha1(lua_State *L);
extern int golapis_encode_base64(lua_State *L);
extern int golapis_decode_base64(lua_State *L);
extern int golapis_decode_base64mime(lua_State *L);
extern int golapis_exit(lua_State *L, int yieldable);
extern int golapis_coroutine_create(lua_State *L);
extern int golapis_coroutine_resume(lua_State *L, int yieldable);
extern int golapis_coroutine_yield(lua_State *L, int yieldable);
extern int golapis_coroutine_status(lua_State *L);
extern int golapis_coroutine_running(lua_State *L);
extern int golapis_thread_spawn(lua_State *L, int yieldable);
extern int golapis_thread_wait(lua_State *L, int yieldable);
extern int golapis_thread_kill(lua_State *L);
extern int golapis_semaphore_new(lua_State *L);
extern int golapis_semaphore_wait(lua_State *L, int yieldable);
extern int golapis_re_exec(lua_State *L);
extern int golapis_tcp_sslhandshake(lua_State *L, int yieldable);
extern int golapis_re_exec_all(lua_State *L);
extern int golapis_semaphore_post(lua_State *L);
extern int golapis_semaphore_count(lua_State *L);
extern int golapis_semaphore_gc(lua_State *L);

// UDP socket functions
extern int golapis_socket_udp_new(lua_State *L);
extern int golapis_udp_setpeername(lua_State *L, int yieldable);
extern int golapis_udp_send(lua_State *L);
extern int golapis_udp_receive(lua_State *L, int yieldable);
extern int golapis_udp_settimeout(lua_State *L);
extern int golapis_udp_close(lua_State *L);
extern int golapis_udp_bind(lua_State *L);
extern int golapis_udp_gc(lua_State *L);

// TCP socket functions
extern int golapis_socket_tcp_new(lua_State *L);
extern int golapis_tcp_connect(lua_State *L, int yieldable);
extern int golapis_tcp_send(lua_State *L, int yieldable);
extern int golapis_tcp_receive(lua_State *L, int yieldable);
extern int golapis_tcp_receiveany(lua_State *L, int yieldable);
extern int golapis_tcp_settimeout(lua_State *L);
extern int golapis_tcp_settimeouts(lua_State *L);
extern int golapis_tcp_close(lua_State *L);
extern int golapis_tcp_setkeepalive(lua_State *L);
extern int golapis_tcp_getreusedtimes(lua_State *L);
extern int golapis_tcp_setoption(lua_State *L);
extern int golapis_tcp_getoption(lua_State *L);
extern int golapis_tcp_gc(lua_State *L);
extern int golapis_tcp_receiveuntil(lua_State *L);
extern int golapis_tcp_until_reader_gc(lua_State *L);

// Location capture (internal subrequest)
extern int golapis_location_capture(lua_State *L, int yieldable);

// Shared dict functions
extern int golapis_shdict_get(lua_State *L);
extern int golapis_shdict_get_stale(lua_State *L);
extern int golapis_shdict_set(lua_State *L);
extern int golapis_shdict_safe_set(lua_State *L);
extern int golapis_shdict_add(lua_State *L);
extern int golapis_shdict_safe_add(lua_State *L);
extern int golapis_shdict_replace(lua_State *L);
extern int golapis_shdict_delete(lua_State *L);
extern int golapis_shdict_incr(lua_State *L);
extern int golapis_shdict_ttl(lua_State *L);
extern int golapis_shdict_expire(lua_State *L);
extern int golapis_shdict_get_keys(lua_State *L);
extern int golapis_shdict_flush_all(lua_State *L);
extern int golapis_shdict_flush_expired(lua_State *L);
extern int golapis_shdict_capacity(lua_State *L);
extern int golapis_shdict_free_space(lua_State *L);
extern int golapis_shdict_lpush(lua_State *L);
extern int golapis_shdict_rpush(lua_State *L);
extern int golapis_shdict_lpop(lua_State *L);
extern int golapis_shdict_rpop(lua_State *L);
extern int golapis_shdict_llen(lua_State *L);

// Phase detection
extern int golapis_get_phase(lua_State *L);

// argf is the index where arg[0] (script name) starts
static void create_arg_table(lua_State *L, const char **argv, int argc, int argf) {
    int i;
    lua_createtable(L, argc - argf, argf);  // array size, hash size
    for (i = 0; i < argc; i++) {
        lua_pushstring(L, argv[i]);
        lua_rawseti(L, -2, i - argf);
    }
    lua_setglobal(L, "arg");
}

static int c_sleep_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_sleep(L, lua_isyieldable(L)));
}

static int c_http_request_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_http_request(L, lua_isyieldable(L)));
}

static int c_http_request_internal_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_http_request_internal(L, lua_isyieldable(L)));
}

static int c_print_wrapper(lua_State *L) {
    return golapis_print(L);
}

static int c_say_wrapper(lua_State *L) {
    return golapis_say(L);
}

static int c_log_wrapper(lua_State *L) {
    int result = golapis_log(L);
    if (result == GOLAPIS_RETHROW) {
        return lua_error(L);
    }
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_req_get_uri_args_wrapper(lua_State *L) {
    return golapis_req_get_uri_args(L);
}

static int c_req_get_headers_wrapper(lua_State *L) {
    return golapis_req_get_headers(L);
}

static int c_req_headers_index_wrapper(lua_State *L) {
    // Reachable directly through getmetatable(headers).__index, and the Go
    // side does a raw get on argument 1
    if (!lua_istable(L, 1)) {
        lua_pushnil(L);
        return 1;
    }
    return golapis_req_headers_index(L);
}

static int c_req_read_body_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_req_read_body(L, lua_isyieldable(L)));
}

static int c_req_get_body_data_wrapper(lua_State *L) {
    return golapis_req_get_body_data(L);
}

static int c_req_get_post_args_wrapper(lua_State *L) {
    return golapis_req_get_post_args(L);
}

static int c_req_start_time_wrapper(lua_State *L) {
    return golapis_req_start_time(L);
}

static int c_req_http_version_wrapper(lua_State *L) {
    return golapis_req_http_version(L);
}

static int c_req_socket_wrapper(lua_State *L) {
    return golapis_req_socket(L);
}

static int c_send_headers_wrapper(lua_State *L) {
    return golapis_send_headers(L);
}

static int c_flush_wrapper(lua_State *L) {
    return golapis_flush(L);
}

// Initialize the headers metatable in the registry (call once during setup)
static void init_headers_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.req.headers");       // Create and register metatable
    lua_pushcfunction(L, c_req_headers_index_wrapper); // Push __index function
    lua_setfield(L, -2, "__index");                    // metatable.__index = function
    lua_pop(L, 1);                                     // Pop metatable (stored in registry)
}

static int c_timer_at_wrapper(lua_State *L) {
    return golapis_timer_at(L);
}

static int c_worker_exiting_wrapper(lua_State *L) {
    return golapis_worker_exiting(L);
}

static int c_timer_pending_count_wrapper(lua_State *L) {
    return golapis_timer_pending_count(L);
}

static int c_timer_running_count_wrapper(lua_State *L) {
    return golapis_timer_running_count(L);
}

static int c_debug_cancel_timers_wrapper(lua_State *L) {
    return golapis_debug_cancel_timers(L);
}

static int c_debug_pending_timer_count_wrapper(lua_State *L) {
    return golapis_debug_pending_timer_count(L);
}

static int c_var_index_wrapper(lua_State *L) {
    int result = golapis_var_index(L);
    if (result < 0) {
        // Error message is on stack - use luaL_error to add location info
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_header_index_wrapper(lua_State *L) {
    int result = golapis_header_index(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_header_newindex_wrapper(lua_State *L) {
    int result = golapis_header_newindex(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_now_wrapper(lua_State *L) {
    return golapis_now(L);
}

static int c_today_wrapper(lua_State *L) {
    return golapis_today(L);
}

static int c_localtime_wrapper(lua_State *L) {
    return golapis_localtime(L);
}

static int c_utctime_wrapper(lua_State *L) {
    return golapis_utctime(L);
}

// Years 1 to 9999, which is what the date formats can represent; NaN fails
// both comparisons.
static void check_timestamp(lua_State *L) {
    lua_Number n = luaL_checknumber(L, 1);
    luaL_argcheck(L, n >= -62135596800.0 && n <= 253402300799.0, 1,
                  "timestamp out of range");
}

static int c_http_time_wrapper(lua_State *L) {
    check_timestamp(L);
    return golapis_http_time(L);
}

static int c_cookie_time_wrapper(lua_State *L) {
    check_timestamp(L);
    return golapis_cookie_time(L);
}

static int c_parse_http_time_wrapper(lua_State *L) {
    luaL_checkstring(L, 1);
    return golapis_parse_http_time(L);
}

static int c_decode_args_wrapper(lua_State *L) {
    int n = lua_gettop(L);
    if (n != 1 && n != 2) {
        return luaL_error(L, "expecting 1 or 2 arguments but seen %d", n);
    }
    luaL_checkstring(L, 1);
    if (n == 2) {
        luaL_checkint(L, 2);
    }
    return golapis_decode_args(L);
}

static int c_req_get_method_wrapper(lua_State *L) {
    return golapis_req_get_method(L);
}

static int c_time_wrapper(lua_State *L) {
    return golapis_time(L);
}

static int c_escape_uri_wrapper(lua_State *L) {
    return golapis_escape_uri(L);
}

static int c_unescape_uri_wrapper(lua_State *L) {
    return golapis_unescape_uri(L);
}

static int c_md5_wrapper(lua_State *L) {
    return golapis_md5(L);
}

static int c_md5_bin_wrapper(lua_State *L) {
    return golapis_md5_bin(L);
}

static int c_sha1_bin_wrapper(lua_State *L) {
    return golapis_sha1_bin(L);
}

static int c_hmac_sha1_wrapper(lua_State *L) {
    return golapis_hmac_sha1(L);
}

static int c_encode_base64_wrapper(lua_State *L) {
    return golapis_encode_base64(L);
}

static int c_decode_base64_wrapper(lua_State *L) {
    return golapis_decode_base64(L);
}

static int c_decode_base64mime_wrapper(lua_State *L) {
    return golapis_decode_base64mime(L);
}

static int c_exit_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_exit(L, lua_isyieldable(L)));
}

static int c_redirect_wrapper(lua_State *L) {
    int n = lua_gettop(L);
    if (n != 1 && n != 2) {
        return luaL_error(L, "expecting one or two arguments");
    }
    luaL_checkstring(L, 1);
    if (n == 2) {
        luaL_checknumber(L, 2);
    }
    return finish_parking_call(L, golapis_redirect(L, lua_isyieldable(L)));
}

static int c_req_set_header_wrapper(lua_State *L) {
    int result = golapis_req_set_header(L);
    if (result == GOLAPIS_RAISE) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_coroutine_create_wrapper(lua_State *L) {
    int result = golapis_coroutine_create(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_coroutine_resume_wrapper(lua_State *L) {
    int result = golapis_coroutine_resume(L, lua_isyieldable(L));
    if (result == -2) {
        return lua_yield(L, lua_gettop(L) - 1);
    }
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_coroutine_yield_wrapper(lua_State *L) {
    int result = golapis_coroutine_yield(L, lua_isyieldable(L));
    if (result == -2) {
        return lua_yield(L, lua_gettop(L));
    }
    if (result == -3) {
        // scheduler yield from a light/entry thread: values are discarded
        return lua_yield(L, 0);
    }
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_coroutine_status_wrapper(lua_State *L) {
    int result = golapis_coroutine_status(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_coroutine_running_wrapper(lua_State *L) {
    return golapis_coroutine_running(L);
}

// thread.spawn yields the new thread object (1 value) so the spawner can be
// posted and the child run first
static int c_thread_spawn_wrapper(lua_State *L) {
    int result = golapis_thread_spawn(L, lua_isyieldable(L));
    if (result == -2) {
        return lua_yield(L, 1);
    }
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_thread_wait_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_thread_wait(L, lua_isyieldable(L)));
}

static int c_thread_kill_wrapper(lua_State *L) {
    int result = golapis_thread_kill(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_semaphore_new_wrapper(lua_State *L) {
    int result = golapis_semaphore_new(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_semaphore_wait_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_semaphore_wait(L, lua_isyieldable(L)));
}

static int c_re_exec_wrapper(lua_State *L) {
    int result = golapis_re_exec(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_re_exec_all_wrapper(lua_State *L) {
    int result = golapis_re_exec_all(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_semaphore_post_wrapper(lua_State *L) {
    int result = golapis_semaphore_post(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_semaphore_count_wrapper(lua_State *L) {
    int result = golapis_semaphore_count(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_semaphore_gc_wrapper(lua_State *L) {
    return golapis_semaphore_gc(L);
}

// Initialize the semaphore metatable in the registry (call once during setup)
static void init_semaphore_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.semaphore");

    lua_newtable(L);
    lua_pushcfunction(L, c_semaphore_wait_wrapper);
    lua_setfield(L, -2, "wait");
    lua_pushcfunction(L, c_semaphore_post_wrapper);
    lua_setfield(L, -2, "post");
    lua_pushcfunction(L, c_semaphore_count_wrapper);
    lua_setfield(L, -2, "count");
    lua_setfield(L, -2, "__index");  // metatable.__index = methods table

    lua_pushcfunction(L, c_semaphore_gc_wrapper);
    lua_setfield(L, -2, "__gc");
    lua_pop(L, 1);
}

static void setup_coroutine_module(lua_State *L) {
    // New coroutine table
    lua_createtable(L, 0, 12);

    // Get old coroutine table
    lua_getglobal(L, "coroutine");
    if (!lua_istable(L, -1)) {
        lua_pop(L, 1);
        return;
    }

    // Preserve standard functions under underscore keys
    lua_getfield(L, -1, "create");
    lua_setfield(L, -3, "_create");
    lua_getfield(L, -1, "resume");
    lua_setfield(L, -3, "_resume");
    lua_getfield(L, -1, "yield");
    lua_setfield(L, -3, "_yield");
    lua_getfield(L, -1, "status");
    lua_setfield(L, -3, "_status");
    lua_getfield(L, -1, "running");
    lua_setfield(L, -3, "_running");
    lua_getfield(L, -1, "wrap");
    lua_setfield(L, -3, "_wrap");

    // Pop old coroutine table
    lua_pop(L, 1);

    // Install Golapis coroutine functions
    lua_pushcfunction(L, c_coroutine_create_wrapper);
    lua_setfield(L, -2, "create");
    lua_pushcfunction(L, c_coroutine_create_wrapper);
    lua_setfield(L, -2, "__create");

    lua_pushcfunction(L, c_coroutine_resume_wrapper);
    lua_setfield(L, -2, "resume");
    lua_pushcfunction(L, c_coroutine_resume_wrapper);
    lua_setfield(L, -2, "__resume");

    lua_pushcfunction(L, c_coroutine_yield_wrapper);
    lua_setfield(L, -2, "yield");
    lua_pushcfunction(L, c_coroutine_yield_wrapper);
    lua_setfield(L, -2, "__yield");

    lua_pushcfunction(L, c_coroutine_status_wrapper);
    lua_setfield(L, -2, "status");
    lua_pushcfunction(L, c_coroutine_status_wrapper);
    lua_setfield(L, -2, "__status");

    lua_pushcfunction(L, c_coroutine_running_wrapper);
    lua_setfield(L, -2, "running");
    lua_pushcfunction(L, c_coroutine_running_wrapper);
    lua_setfield(L, -2, "__running");

    // Set global "coroutine" to new table
    lua_setglobal(L, "coroutine");
}

// No-op - Go's time.Now() is already fast (VDSO). Exists for API compatibility.
static int c_update_time_noop(lua_State *L) {
    (void)L;
    return 0;
}

// UDP socket wrappers
static int c_socket_udp_new_wrapper(lua_State *L) {
    return golapis_socket_udp_new(L);
}

static int c_udp_setpeername_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_udp_setpeername(L, lua_isyieldable(L)));
}

static int c_udp_send_wrapper(lua_State *L) {
    return golapis_udp_send(L);
}

static int c_udp_receive_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_udp_receive(L, lua_isyieldable(L)));
}

static int c_udp_settimeout_wrapper(lua_State *L) {
    return golapis_udp_settimeout(L);
}

static int c_udp_close_wrapper(lua_State *L) {
    return golapis_udp_close(L);
}

static int c_udp_bind_wrapper(lua_State *L) {
    return golapis_udp_bind(L);
}

static int c_udp_gc_wrapper(lua_State *L) {
    return golapis_udp_gc(L);
}

// TCP socket wrappers
static int c_socket_tcp_new_wrapper(lua_State *L) {
    return golapis_socket_tcp_new(L);
}

static int c_tcp_connect_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_connect(L, lua_isyieldable(L)));
}

static int c_tcp_send_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_send(L, lua_isyieldable(L)));
}

static int c_tcp_receive_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_receive(L, lua_isyieldable(L)));
}

static int c_tcp_receiveany_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_receiveany(L, lua_isyieldable(L)));
}

static int c_tcp_settimeout_wrapper(lua_State *L) {
    int result = golapis_tcp_settimeout(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_tcp_settimeouts_wrapper(lua_State *L) {
    int result = golapis_tcp_settimeouts(L);
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_tcp_close_wrapper(lua_State *L) {
    return golapis_tcp_close(L);
}

static int c_tcp_setkeepalive_wrapper(lua_State *L) {
    return golapis_tcp_setkeepalive(L);
}

static int c_tcp_sslhandshake_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_sslhandshake(L, lua_isyieldable(L)));
}

static int c_tcp_getreusedtimes_wrapper(lua_State *L) {
    return golapis_tcp_getreusedtimes(L);
}

static int c_tcp_setoption_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_setoption(L));
}

static int c_tcp_getoption_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_tcp_getoption(L));
}

static int c_tcp_gc_wrapper(lua_State *L) {
    return golapis_tcp_gc(L);
}

static int c_tcp_receiveuntil_wrapper(lua_State *L) {
    int result = golapis_tcp_receiveuntil(L);
    if (result == GOLAPIS_RETHROW) {
        return lua_error(L);
    }
    if (result < 0) {
        return luaL_error(L, "%s", lua_tostring(L, -1));
    }
    return result;
}

static int c_tcp_until_reader_gc_wrapper(lua_State *L) {
    return golapis_tcp_until_reader_gc(L);
}

// Initialize the metatable for receiveuntil reader-state userdata (GC only)
static void init_tcp_until_reader_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.socket.tcp.reader");
    lua_pushcfunction(L, c_tcp_until_reader_gc_wrapper);
    lua_setfield(L, -2, "__gc");
    lua_pop(L, 1);
}

static int c_get_phase_wrapper(lua_State *L) {
    return golapis_get_phase(L);
}

static int c_location_capture_wrapper(lua_State *L) {
    return finish_parking_call(L, golapis_location_capture(L, lua_isyieldable(L)));
}

// Shared dict wrappers: a negative return from the Go function means a Lua
// error message was pushed and must be raised (bad zone/argument errors).
#define GOLAPIS_SHDICT_WRAPPER(name) \
    static int c_shdict_##name##_wrapper(lua_State *L) { \
        int result = golapis_shdict_##name(L); \
        if (result < 0) { \
            return luaL_error(L, "%s", lua_tostring(L, -1)); \
        } \
        return result; \
    }

GOLAPIS_SHDICT_WRAPPER(get)
GOLAPIS_SHDICT_WRAPPER(get_stale)
GOLAPIS_SHDICT_WRAPPER(set)
GOLAPIS_SHDICT_WRAPPER(safe_set)
GOLAPIS_SHDICT_WRAPPER(add)
GOLAPIS_SHDICT_WRAPPER(safe_add)
GOLAPIS_SHDICT_WRAPPER(replace)
GOLAPIS_SHDICT_WRAPPER(delete)
GOLAPIS_SHDICT_WRAPPER(incr)
GOLAPIS_SHDICT_WRAPPER(ttl)
GOLAPIS_SHDICT_WRAPPER(expire)
GOLAPIS_SHDICT_WRAPPER(get_keys)
GOLAPIS_SHDICT_WRAPPER(flush_all)
GOLAPIS_SHDICT_WRAPPER(flush_expired)
GOLAPIS_SHDICT_WRAPPER(capacity)
GOLAPIS_SHDICT_WRAPPER(free_space)
GOLAPIS_SHDICT_WRAPPER(lpush)
GOLAPIS_SHDICT_WRAPPER(rpush)
GOLAPIS_SHDICT_WRAPPER(lpop)
GOLAPIS_SHDICT_WRAPPER(rpop)
GOLAPIS_SHDICT_WRAPPER(llen)

// Main table __index metamethod
// Stack: [golapis_table, key]
static int c_main_index_wrapper(lua_State *L) {
    // Reachable directly through getmetatable(golapis).__index, and the raw
    // access below doesn't check what it is handed
    luaL_checktype(L, 1, LUA_TTABLE);
    lua_settop(L, 2);
    if (lua_type(L, 2) == LUA_TSTRING) {
        const char *key = lua_tostring(L, 2);
        if (strcmp(key, "status") == 0) {
            return golapis_status_get(L);
        }
        if (strcmp(key, "headers_sent") == 0) {
            return golapis_headers_sent_get(L);
        }
    }
    // Fall through: rawget the key from the table
    lua_rawget(L, 1);
    return 1;
}

// Main table __newindex metamethod
// Stack: [golapis_table, key, value]
static int c_main_newindex_wrapper(lua_State *L) {
    luaL_checktype(L, 1, LUA_TTABLE);
    lua_settop(L, 3);
    if (lua_type(L, 2) == LUA_TSTRING) {
        const char *key = lua_tostring(L, 2);
        if (strcmp(key, "status") == 0) {
            int result = golapis_status_set(L);
            if (result < 0) {
                return luaL_error(L, "%s", lua_tostring(L, -1));
            }
            return result;
        }
        if (strcmp(key, "headers_sent") == 0) {
            return luaL_error(L, "attempt to assign read-only field 'headers_sent'");
        }
    }
    // Fall through: rawset the key/value in the table
    lua_rawset(L, 1);
    return 0;
}

// Initialize the main golapis metatable in the registry (call once during setup)
static void init_main_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.main");              // Create and register metatable
    lua_pushcfunction(L, c_main_index_wrapper);
    lua_setfield(L, -2, "__index");                    // metatable.__index = handler
    lua_pushcfunction(L, c_main_newindex_wrapper);
    lua_setfield(L, -2, "__newindex");                 // metatable.__newindex = handler
    lua_pop(L, 1);                                     // Pop metatable (stored in registry)
}

// Initialize the UDP socket metatable in the registry (call once during setup)
static void init_udp_socket_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.socket.udp");

    // Create methods table for __index
    lua_newtable(L);
    lua_pushcfunction(L, c_udp_setpeername_wrapper);
    lua_setfield(L, -2, "setpeername");
    lua_pushcfunction(L, c_udp_send_wrapper);
    lua_setfield(L, -2, "send");
    lua_pushcfunction(L, c_udp_receive_wrapper);
    lua_setfield(L, -2, "receive");
    lua_pushcfunction(L, c_udp_settimeout_wrapper);
    lua_setfield(L, -2, "settimeout");
    lua_pushcfunction(L, c_udp_close_wrapper);
    lua_setfield(L, -2, "close");
    lua_pushcfunction(L, c_udp_bind_wrapper);
    lua_setfield(L, -2, "bind");
    lua_setfield(L, -2, "__index");  // metatable.__index = methods table

    // GC metamethod
    lua_pushcfunction(L, c_udp_gc_wrapper);
    lua_setfield(L, -2, "__gc");

    lua_pop(L, 1);  // Pop metatable (stored in registry)
}

// Initialize the TCP socket metatable in the registry (call once during setup)
static void init_tcp_socket_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.socket.tcp");

    // Create methods table for __index
    lua_newtable(L);
    lua_pushcfunction(L, c_tcp_connect_wrapper);
    lua_setfield(L, -2, "connect");
    lua_pushcfunction(L, c_tcp_send_wrapper);
    lua_setfield(L, -2, "send");
    lua_pushcfunction(L, c_tcp_receive_wrapper);
    lua_setfield(L, -2, "receive");
    lua_pushcfunction(L, c_tcp_receiveany_wrapper);
    lua_setfield(L, -2, "receiveany");
    lua_pushcfunction(L, c_tcp_receiveuntil_wrapper);
    lua_setfield(L, -2, "receiveuntil");
    lua_pushcfunction(L, c_tcp_settimeout_wrapper);
    lua_setfield(L, -2, "settimeout");
    lua_pushcfunction(L, c_tcp_settimeouts_wrapper);
    lua_setfield(L, -2, "settimeouts");
    lua_pushcfunction(L, c_tcp_close_wrapper);
    lua_setfield(L, -2, "close");
    lua_pushcfunction(L, c_tcp_setkeepalive_wrapper);
    lua_setfield(L, -2, "setkeepalive");
    lua_pushcfunction(L, c_tcp_sslhandshake_wrapper);
    lua_setfield(L, -2, "sslhandshake");
    lua_pushcfunction(L, c_tcp_getreusedtimes_wrapper);
    lua_setfield(L, -2, "getreusedtimes");
    lua_pushcfunction(L, c_tcp_setoption_wrapper);
    lua_setfield(L, -2, "setoption");
    lua_pushcfunction(L, c_tcp_getoption_wrapper);
    lua_setfield(L, -2, "getoption");
    lua_setfield(L, -2, "__index");  // metatable.__index = methods table

    // GC metamethod
    lua_pushcfunction(L, c_tcp_gc_wrapper);
    lua_setfield(L, -2, "__gc");

    lua_pop(L, 1);  // Pop metatable (stored in registry)
}

// Initialize the shared dict metatable in the registry (call once during setup)
static void init_shdict_metatable(lua_State *L) {
    luaL_newmetatable(L, "golapis.shdict");

    // Create methods table for __index
    lua_newtable(L);
    lua_pushcfunction(L, c_shdict_get_wrapper);
    lua_setfield(L, -2, "get");
    lua_pushcfunction(L, c_shdict_get_stale_wrapper);
    lua_setfield(L, -2, "get_stale");
    lua_pushcfunction(L, c_shdict_set_wrapper);
    lua_setfield(L, -2, "set");
    lua_pushcfunction(L, c_shdict_safe_set_wrapper);
    lua_setfield(L, -2, "safe_set");
    lua_pushcfunction(L, c_shdict_add_wrapper);
    lua_setfield(L, -2, "add");
    lua_pushcfunction(L, c_shdict_safe_add_wrapper);
    lua_setfield(L, -2, "safe_add");
    lua_pushcfunction(L, c_shdict_replace_wrapper);
    lua_setfield(L, -2, "replace");
    lua_pushcfunction(L, c_shdict_delete_wrapper);
    lua_setfield(L, -2, "delete");
    lua_pushcfunction(L, c_shdict_incr_wrapper);
    lua_setfield(L, -2, "incr");
    lua_pushcfunction(L, c_shdict_ttl_wrapper);
    lua_setfield(L, -2, "ttl");
    lua_pushcfunction(L, c_shdict_expire_wrapper);
    lua_setfield(L, -2, "expire");
    lua_pushcfunction(L, c_shdict_get_keys_wrapper);
    lua_setfield(L, -2, "get_keys");
    lua_pushcfunction(L, c_shdict_flush_all_wrapper);
    lua_setfield(L, -2, "flush_all");
    lua_pushcfunction(L, c_shdict_flush_expired_wrapper);
    lua_setfield(L, -2, "flush_expired");
    lua_pushcfunction(L, c_shdict_capacity_wrapper);
    lua_setfield(L, -2, "capacity");
    lua_pushcfunction(L, c_shdict_free_space_wrapper);
    lua_setfield(L, -2, "free_space");
    lua_pushcfunction(L, c_shdict_lpush_wrapper);
    lua_setfield(L, -2, "lpush");
    lua_pushcfunction(L, c_shdict_rpush_wrapper);
    lua_setfield(L, -2, "rpush");
    lua_pushcfunction(L, c_shdict_lpop_wrapper);
    lua_setfield(L, -2, "lpop");
    lua_pushcfunction(L, c_shdict_rpop_wrapper);
    lua_setfield(L, -2, "rpop");
    lua_pushcfunction(L, c_shdict_llen_wrapper);
    lua_setfield(L, -2, "llen");
    lua_setfield(L, -2, "__index");  // metatable.__index = methods table

    lua_pop(L, 1);  // Pop metatable (stored in registry)
}

static int setup_golapis_global(lua_State *L) {
    lua_newtable(L);                    // Create new table `golapis`

    lua_pushstring(L, "1.0.0");
    lua_setfield(L, -2, "version");

    lua_pushcfunction(L, c_sleep_wrapper);
    lua_setfield(L, -2, "sleep");

    lua_pushcfunction(L, c_now_wrapper);
    lua_setfield(L, -2, "now");

    lua_pushcfunction(L, c_update_time_noop);
    lua_setfield(L, -2, "update_time");

    lua_pushcfunction(L, c_today_wrapper);
    lua_setfield(L, -2, "today");

    lua_pushcfunction(L, c_localtime_wrapper);
    lua_setfield(L, -2, "localtime");

    lua_pushcfunction(L, c_utctime_wrapper);
    lua_setfield(L, -2, "utctime");

    lua_pushcfunction(L, c_http_time_wrapper);
    lua_setfield(L, -2, "http_time");

    lua_pushcfunction(L, c_cookie_time_wrapper);
    lua_setfield(L, -2, "cookie_time");

    lua_pushcfunction(L, c_parse_http_time_wrapper);
    lua_setfield(L, -2, "parse_http_time");

    lua_pushcfunction(L, c_decode_args_wrapper);
    lua_setfield(L, -2, "decode_args");

    lua_pushcfunction(L, c_time_wrapper);
    lua_setfield(L, -2, "time");

    lua_pushcfunction(L, c_print_wrapper);
    lua_setfield(L, -2, "print");

    lua_pushcfunction(L, c_say_wrapper);
    lua_setfield(L, -2, "say");

    lua_pushcfunction(L, c_send_headers_wrapper);
    lua_setfield(L, -2, "send_headers");

    lua_pushcfunction(L, c_flush_wrapper);
    lua_setfield(L, -2, "flush");

    // config table (ngx.config equivalent) so libraries that feature-detect
    // on ngx_lua_version can load
    lua_newtable(L);
    lua_pushboolean(L, 0);
    lua_setfield(L, -2, "debug");
    lua_pushstring(L, "http");
    lua_setfield(L, -2, "subsystem");
    lua_pushinteger(L, 10028);
    lua_setfield(L, -2, "ngx_lua_version");
    lua_pushinteger(L, 1027001);
    lua_setfield(L, -2, "nginx_version");
    lua_setfield(L, -2, "config");

    lua_pushcfunction(L, c_log_wrapper);
    lua_setfield(L, -2, "log");

    lua_pushcfunction(L, c_exit_wrapper);
    lua_setfield(L, -2, "exit");
    lua_pushcfunction(L, c_redirect_wrapper);
    lua_setfield(L, -2, "redirect");

    lua_pushcfunction(L, c_escape_uri_wrapper);
    lua_setfield(L, -2, "escape_uri");

    lua_pushcfunction(L, c_unescape_uri_wrapper);
    lua_setfield(L, -2, "unescape_uri");

    lua_pushcfunction(L, c_md5_wrapper);
    lua_setfield(L, -2, "md5");

    lua_pushcfunction(L, c_md5_bin_wrapper);
    lua_setfield(L, -2, "md5_bin");

    lua_pushcfunction(L, c_sha1_bin_wrapper);
    lua_setfield(L, -2, "sha1_bin");

    lua_pushcfunction(L, c_hmac_sha1_wrapper);
    lua_setfield(L, -2, "hmac_sha1");

    lua_pushcfunction(L, c_encode_base64_wrapper);
    lua_setfield(L, -2, "encode_base64");

    lua_pushcfunction(L, c_decode_base64_wrapper);
    lua_setfield(L, -2, "decode_base64");

    lua_pushcfunction(L, c_decode_base64mime_wrapper);
    lua_setfield(L, -2, "decode_base64mime");

    // Register golapis.null as lightuserdata(NULL)
    lua_pushlightuserdata(L, NULL);
    lua_setfield(L, -2, "null");

    // HTTP status codes (ngx.HTTP_* equivalents)
    lua_pushinteger(L, 100);
    lua_setfield(L, -2, "HTTP_CONTINUE");
    lua_pushinteger(L, 101);
    lua_setfield(L, -2, "HTTP_SWITCHING_PROTOCOLS");
    lua_pushinteger(L, 200);
    lua_setfield(L, -2, "HTTP_OK");
    lua_pushinteger(L, 201);
    lua_setfield(L, -2, "HTTP_CREATED");
    lua_pushinteger(L, 202);
    lua_setfield(L, -2, "HTTP_ACCEPTED");
    lua_pushinteger(L, 204);
    lua_setfield(L, -2, "HTTP_NO_CONTENT");
    lua_pushinteger(L, 206);
    lua_setfield(L, -2, "HTTP_PARTIAL_CONTENT");
    lua_pushinteger(L, 300);
    lua_setfield(L, -2, "HTTP_SPECIAL_RESPONSE");
    lua_pushinteger(L, 301);
    lua_setfield(L, -2, "HTTP_MOVED_PERMANENTLY");
    lua_pushinteger(L, 302);
    lua_setfield(L, -2, "HTTP_MOVED_TEMPORARILY");
    lua_pushinteger(L, 303);
    lua_setfield(L, -2, "HTTP_SEE_OTHER");
    lua_pushinteger(L, 304);
    lua_setfield(L, -2, "HTTP_NOT_MODIFIED");
    lua_pushinteger(L, 307);
    lua_setfield(L, -2, "HTTP_TEMPORARY_REDIRECT");
    lua_pushinteger(L, 308);
    lua_setfield(L, -2, "HTTP_PERMANENT_REDIRECT");
    lua_pushinteger(L, 400);
    lua_setfield(L, -2, "HTTP_BAD_REQUEST");
    lua_pushinteger(L, 401);
    lua_setfield(L, -2, "HTTP_UNAUTHORIZED");
    lua_pushinteger(L, 402);
    lua_setfield(L, -2, "HTTP_PAYMENT_REQUIRED");
    lua_pushinteger(L, 403);
    lua_setfield(L, -2, "HTTP_FORBIDDEN");
    lua_pushinteger(L, 404);
    lua_setfield(L, -2, "HTTP_NOT_FOUND");
    lua_pushinteger(L, 405);
    lua_setfield(L, -2, "HTTP_NOT_ALLOWED");
    lua_pushinteger(L, 406);
    lua_setfield(L, -2, "HTTP_NOT_ACCEPTABLE");
    lua_pushinteger(L, 408);
    lua_setfield(L, -2, "HTTP_REQUEST_TIMEOUT");
    lua_pushinteger(L, 409);
    lua_setfield(L, -2, "HTTP_CONFLICT");
    lua_pushinteger(L, 410);
    lua_setfield(L, -2, "HTTP_GONE");
    lua_pushinteger(L, 426);
    lua_setfield(L, -2, "HTTP_UPGRADE_REQUIRED");
    lua_pushinteger(L, 429);
    lua_setfield(L, -2, "HTTP_TOO_MANY_REQUESTS");
    lua_pushinteger(L, 444);
    lua_setfield(L, -2, "HTTP_CLOSE");
    lua_pushinteger(L, 451);
    lua_setfield(L, -2, "HTTP_ILLEGAL");
    lua_pushinteger(L, 500);
    lua_setfield(L, -2, "HTTP_INTERNAL_SERVER_ERROR");
    lua_pushinteger(L, 501);
    lua_setfield(L, -2, "HTTP_METHOD_NOT_IMPLEMENTED");
    lua_pushinteger(L, 502);
    lua_setfield(L, -2, "HTTP_BAD_GATEWAY");
    lua_pushinteger(L, 503);
    lua_setfield(L, -2, "HTTP_SERVICE_UNAVAILABLE");
    lua_pushinteger(L, 504);
    lua_setfield(L, -2, "HTTP_GATEWAY_TIMEOUT");
    lua_pushinteger(L, 505);
    lua_setfield(L, -2, "HTTP_VERSION_NOT_SUPPORTED");
    lua_pushinteger(L, 507);
    lua_setfield(L, -2, "HTTP_INSUFFICIENT_STORAGE");

    // Special codes (ngx.OK, ngx.ERROR equivalents)
    lua_pushinteger(L, 0);
    lua_setfield(L, -2, "OK");
    lua_pushinteger(L, -1);
    lua_setfield(L, -2, "ERROR");

    // Nginx log level constants (ngx.STDERR .. ngx.DEBUG)
    lua_pushinteger(L, 0);
    lua_setfield(L, -2, "STDERR");
    lua_pushinteger(L, 1);
    lua_setfield(L, -2, "EMERG");
    lua_pushinteger(L, 2);
    lua_setfield(L, -2, "ALERT");
    lua_pushinteger(L, 3);
    lua_setfield(L, -2, "CRIT");
    lua_pushinteger(L, 4);
    lua_setfield(L, -2, "ERR");
    lua_pushinteger(L, 5);
    lua_setfield(L, -2, "WARN");
    lua_pushinteger(L, 6);
    lua_setfield(L, -2, "NOTICE");
    lua_pushinteger(L, 7);
    lua_setfield(L, -2, "INFO");
    lua_pushinteger(L, 8);
    lua_setfield(L, -2, "DEBUG");

    // Create http table
    lua_newtable(L);
    lua_pushcfunction(L, c_http_request_wrapper);
    lua_setfield(L, -2, "request");
    lua_pushcfunction(L, c_http_request_internal_wrapper);
    lua_setfield(L, -2, "_request");
    lua_setfield(L, -2, "http");        // Add http table to `golapis`

    // Create req table (for HTTP request inspection functions)
    lua_newtable(L);
    lua_pushcfunction(L, c_req_get_uri_args_wrapper);
    lua_setfield(L, -2, "get_uri_args");
    lua_pushcfunction(L, c_req_get_method_wrapper);
    lua_setfield(L, -2, "get_method");
    lua_pushcfunction(L, c_req_set_header_wrapper);
    lua_setfield(L, -2, "_set_header");
    lua_pushcfunction(L, c_req_get_headers_wrapper);
    lua_setfield(L, -2, "get_headers");
    lua_pushcfunction(L, c_req_read_body_wrapper);
    lua_setfield(L, -2, "read_body");
    lua_pushcfunction(L, c_req_get_body_data_wrapper);
    lua_setfield(L, -2, "get_body_data");
    lua_pushcfunction(L, c_req_get_post_args_wrapper);
    lua_setfield(L, -2, "get_post_args");
    lua_pushcfunction(L, c_req_start_time_wrapper);
    lua_setfield(L, -2, "start_time");
    lua_pushcfunction(L, c_req_http_version_wrapper);
    lua_setfield(L, -2, "http_version");
    lua_pushcfunction(L, c_req_socket_wrapper);
    lua_setfield(L, -2, "socket");
    lua_setfield(L, -2, "req");         // Add req table to `golapis`

    // Create timer table
    lua_newtable(L);
    lua_pushcfunction(L, c_timer_at_wrapper);
    lua_setfield(L, -2, "at");
    lua_pushcfunction(L, c_timer_pending_count_wrapper);
    lua_setfield(L, -2, "pending_count");
    lua_pushcfunction(L, c_timer_running_count_wrapper);
    lua_setfield(L, -2, "running_count");
    lua_setfield(L, -2, "timer");       // Add timer table to `golapis`

    // Create worker table; id/count/pid are filled in by bootstrap.lua
    lua_newtable(L);
    lua_pushcfunction(L, c_worker_exiting_wrapper);
    lua_setfield(L, -2, "exiting");
    lua_setfield(L, -2, "worker");

    // Create thread table (light threads)
    lua_newtable(L);
    lua_pushcfunction(L, c_thread_spawn_wrapper);
    lua_setfield(L, -2, "spawn");
    lua_pushcfunction(L, c_thread_wait_wrapper);
    lua_setfield(L, -2, "wait");
    lua_pushcfunction(L, c_thread_kill_wrapper);
    lua_setfield(L, -2, "kill");
    lua_setfield(L, -2, "thread");      // Add thread table to `golapis`

    // Create semaphore table (ngx.semaphore equivalent)
    lua_newtable(L);
    lua_pushcfunction(L, c_semaphore_new_wrapper);
    lua_setfield(L, -2, "new");
    lua_setfield(L, -2, "semaphore");   // Add semaphore table to `golapis`

    // Regex primitives; bootstrap.lua builds ngx.re's API on top of them
    lua_newtable(L);
    lua_pushcfunction(L, c_re_exec_wrapper);
    lua_setfield(L, -2, "_exec");
    lua_pushcfunction(L, c_re_exec_all_wrapper);
    lua_setfield(L, -2, "_exec_all");
    lua_setfield(L, -2, "re");          // Add re table to `golapis`

    // Create debug table
    lua_newtable(L);
    lua_pushcfunction(L, c_debug_cancel_timers_wrapper);
    lua_setfield(L, -2, "cancel_timers");
    lua_pushcfunction(L, c_debug_pending_timer_count_wrapper);
    lua_setfield(L, -2, "pending_timer_count");
    lua_setfield(L, -2, "debug");       // Add debug table to `golapis`

    // Create var proxy table with __index metatable
    lua_newtable(L);                    // Create empty 'var' table
    lua_newtable(L);                    // Create metatable
    lua_pushcfunction(L, c_var_index_wrapper);
    lua_setfield(L, -2, "__index");     // metatable.__index = handler
    lua_setmetatable(L, -2);            // setmetatable(var, metatable)
    lua_setfield(L, -2, "var");         // golapis.var = var

    // Create header proxy table with __index and __newindex metamethods
    lua_newtable(L);                    // Create empty 'header' table
    lua_newtable(L);                    // Create metatable
    lua_pushcfunction(L, c_header_index_wrapper);
    lua_setfield(L, -2, "__index");     // metatable.__index = read handler
    lua_pushcfunction(L, c_header_newindex_wrapper);
    lua_setfield(L, -2, "__newindex");  // metatable.__newindex = write handler
    lua_setmetatable(L, -2);            // setmetatable(header, metatable)
    lua_setfield(L, -2, "header");      // golapis.header = header

    // Create socket table (for TCP/UDP cosockets)
    lua_newtable(L);
    lua_pushcfunction(L, c_socket_udp_new_wrapper);
    lua_setfield(L, -2, "udp");
    lua_pushcfunction(L, c_socket_tcp_new_wrapper);
    lua_setfield(L, -2, "tcp");
    lua_setfield(L, -2, "socket");      // golapis.socket = { udp = fn, tcp = fn }

    // Create location table (for internal subrequests)
    lua_newtable(L);
    lua_pushcfunction(L, c_location_capture_wrapper);
    lua_setfield(L, -2, "capture");
    lua_setfield(L, -2, "location");     // golapis.location = { capture = fn }

    // Add get_phase function (for ngx compatibility)
    lua_pushcfunction(L, c_get_phase_wrapper);
    lua_setfield(L, -2, "get_phase");

    // Create shared table; dict objects are added from Go in setupSharedDicts
    lua_newtable(L);
    lua_setfield(L, -2, "shared");      // golapis.shared = {}

    // Initialize cached metatables
    init_headers_metatable(L);
    init_main_metatable(L);
    init_udp_socket_metatable(L);
    init_tcp_socket_metatable(L);
    init_semaphore_metatable(L);
    init_tcp_until_reader_metatable(L);
    init_shdict_metatable(L);

    // Apply metatable to golapis table (for status magic key)
    luaL_getmetatable(L, "golapis.main");  // Push cached metatable from registry
    lua_setmetatable(L, -2);               // setmetatable(golapis, metatable)

    lua_pushvalue(L, -1);               // Duplicate table for registry ref
    int ref = luaL_ref(L, LUA_REGISTRYINDEX);

    lua_setglobal(L, "golapis");        // Set global golapis = table
    return ref;
}

*/
import "C"
import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

//go:embed bootstrap.lua
var luaBootstrap string

//go:embed http.lua
var httpLua string

// bufferPool is used to reduce allocations in golapisOutput
var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

//export golapis_http_request
func golapis_http_request(L *C.lua_State, yieldable C.int) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "http.request expects exactly one argument (url)")
		return 2
	}

	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "http.request argument must be a string")
		return 2
	}

	url_str := C.GoString(C.lua_tostring_wrapper(L, 1))

	// Get the current thread for async resumption
	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "http.request: could not find thread context")
		return 2
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	// Start async HTTP request
	go func() {
		resp, err := http.Get(url_str)

		var returnVals []interface{}

		if err != nil {
			returnVals = []interface{}{nil, err.Error()}
		} else {
			body, readErr := ioutil.ReadAll(resp.Body)
			resp.Body.Close()

			if readErr != nil {
				returnVals = []interface{}{nil, readErr.Error()}
			} else {
				returnVals = []interface{}{
					string(body),
					resp.StatusCode,
					resp.Header,
				}
			}
		}

		thread.state.eventChan <- &StateEvent{
			Type:         EventResumeThread,
			Thread:       thread,
			Co:           issuingCo,
			ResumeValues: returnVals,
			Response:     nil,
		}
	}()

	return C.GOLAPIS_PARK
}

// optTable reads fields of a Lua options table. A field read can run an
// __index metamethod that raises: the first such failure leaves the error
// value on top of the stack and every later read becomes a no-op, so a caller
// reads everything it needs, then checks failed once and returns
// GOLAPIS_RETHROW before pushing anything else.
type optTable struct {
	L      *C.lua_State
	idx    C.int
	failed bool
}

// push leaves the field's value on the stack and reports true; the caller
// pops it. It reports false with nothing to pop once a read has failed.
func (o *optTable) push(field string) bool {
	if o.failed {
		return false
	}
	cfield := C.CString(field)
	defer C.free(unsafe.Pointer(cfield))
	if C.golapis_getfield(o.L, o.idx, cfield) == 0 {
		o.failed = true
		return false
	}
	return true
}

// str uses lua_tolstring so binary data with embedded NULs survives
func (o *optTable) str(field string) string {
	if !o.push(field) {
		return ""
	}
	defer C.lua_pop_wrapper(o.L, 1)
	if C.lua_isstring(o.L, -1) != 0 {
		var len C.size_t
		cstr := C.lua_tolstring_wrapper(o.L, -1, &len)
		return C.GoStringN(cstr, C.int(len))
	}
	return ""
}

func (o *optTable) strDefault(field, def string) string {
	if s := o.str(field); s != "" {
		return s
	}
	return def
}

func (o *optTable) boolDefault(field string, def bool) bool {
	if !o.push(field) {
		return def
	}
	defer C.lua_pop_wrapper(o.L, 1)
	if C.lua_isnil_wrapper(o.L, -1) != 0 {
		return def
	}
	return C.lua_toboolean(o.L, -1) != 0
}

func (o *optTable) intDefault(field string, def int) int {
	return int(o.float64Default(field, float64(def)))
}

func (o *optTable) float64Default(field string, def float64) float64 {
	if !o.push(field) {
		return def
	}
	defer C.lua_pop_wrapper(o.L, 1)
	if C.lua_isnumber(o.L, -1) != 0 {
		return float64(C.lua_tonumber(o.L, -1))
	}
	return def
}

func (o *optTable) headers(field string) http.Header {
	headers := make(http.Header)
	if !o.push(field) {
		return headers
	}
	L := o.L
	defer C.lua_pop_wrapper(L, 1)

	if C.lua_istable_wrapper(L, -1) == 0 {
		return headers
	}

	C.lua_pushnil(L) // first key
	for C.lua_next_wrapper(L, -2) != 0 {
		// key at -2, value at -1. Only real string keys: lua_tostring would
		// convert a number key in place, and lua_next raises on the next
		// step when handed a key the table doesn't hold.
		if C.lua_type(L, -2) == C.LUA_TSTRING && C.lua_isstring(L, -1) != 0 {
			key := C.GoString(C.lua_tostring_wrapper(L, -2))
			value := C.GoString(C.lua_tostring_wrapper(L, -1))
			headers.Add(key, value)
		}
		C.lua_pop_wrapper(L, 1) // pop value, keep key for next iteration
	}

	return headers
}

//export golapis_http_request_internal
func golapis_http_request_internal(L *C.lua_State, yieldable C.int) C.int {
	if C.lua_istable_wrapper(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "http._request expects table argument")
		return 2
	}

	opts := optTable{L: L, idx: 1}
	url := opts.str("url")
	method := opts.strDefault("method", "GET")
	bodyStr := opts.str("body")
	headers := opts.headers("headers")
	followRedirects := opts.boolDefault("redirect", true)
	maxRedirects := opts.intDefault("maxredirects", 5)
	timeoutSecs := opts.float64Default("timeout", 30.0)
	if opts.failed {
		return C.GOLAPIS_RETHROW
	}

	if url == "" {
		C.lua_pushnil(L)
		pushGoString(L, "missing url")
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "http._request: could not find thread context")
		return 2
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	go func() {
		var body io.Reader
		if bodyStr != "" {
			body = strings.NewReader(bodyStr)
		}

		req, err := http.NewRequest(method, url, body)
		if err != nil {
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{nil, err.Error()},
			}
			return
		}

		// Set headers
		for k, v := range headers {
			for _, val := range v {
				// Host header must be set via req.Host, not req.Header
				if strings.EqualFold(k, "Host") {
					req.Host = val
				} else {
					req.Header.Add(k, val)
				}
			}
		}

		// Configure redirect handling and timeout
		redirectCount := 0
		client := &http.Client{
			Timeout: time.Duration(timeoutSecs * float64(time.Second)),
			CheckRedirect: func(r *http.Request, via []*http.Request) error {
				if !followRedirects {
					return http.ErrUseLastResponse
				}
				redirectCount++
				if redirectCount > maxRedirects {
					return fmt.Errorf("stopped after %d redirects", maxRedirects)
				}
				return nil
			},
		}

		resp, err := client.Do(req)
		if err != nil {
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{nil, err.Error()},
			}
			return
		}
		defer resp.Body.Close()

		respBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			thread.state.eventChan <- &StateEvent{
				Type:         EventResumeThread,
				Thread:       thread,
				Co:           issuingCo,
				ResumeValues: []interface{}{nil, readErr.Error()},
			}
			return
		}

		statusLine := resp.Status // e.g., "200 OK"

		thread.state.eventChan <- &StateEvent{
			Type:   EventResumeThread,
			Thread: thread,
			Co:     issuingCo,
			ResumeValues: []interface{}{
				string(respBody),
				resp.StatusCode,
				resp.Header,
				statusLine,
			},
		}
	}()

	return C.GOLAPIS_PARK
}

//export golapis_location_capture
func golapis_location_capture(L *C.lua_State, yieldable C.int) C.int {
	if C.lua_gettop(L) < 1 || C.lua_type(L, 1) != C.LUA_TSTRING {
		C.lua_pushnil(L)
		pushGoString(L, "location.capture expects a URI string")
		return 2
	}

	uri := string(luaStringBytes(L, 1))

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "location.capture: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state
	if thread.request == nil {
		C.lua_pushnil(L)
		pushGoString(L, "location.capture can only be called from HTTP request context")
		return 2
	}

	// Checked before parsing too: url.Parse rejects a raw NUL with its own error
	rawPath, _, _ := strings.Cut(uri, "?")
	if rawPath == "" || unsafeURIPath(rawPath) {
		pushGoString(L, "unsafe uri in argument #1: "+uri)
		return C.GOLAPIS_RAISE
	}

	parse := url.Parse
	if strings.HasPrefix(uri, "/") {
		// url.Parse would read a leading "//segment" as a host
		parse = url.ParseRequestURI
	}
	parsedURL, err := parse(uri)
	if err != nil {
		C.lua_pushnil(L)
		pushGoString(L, fmt.Sprintf("location.capture: invalid URI: %s", err))
		return 2
	}
	if unsafeURIPath(parsedURL.Path) {
		pushGoString(L, "unsafe uri in argument #1: "+uri)
		return C.GOLAPIS_RAISE
	}
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}

	httpReq := &http.Request{
		Method:     "GET",
		URL:        parsedURL,
		RequestURI: parsedURL.RequestURI(),
		Header:     make(http.Header),
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
	}

	// The mux would answer a repeated slash or "." segment with a redirect
	if normalized, ok := normalizeRequestPath(httpReq); ok {
		httpReq = normalized
	}

	req := NewGolapisRequest(httpReq)

	if thread.state.httpMux != nil {
		// Route through the HTTP mux so file-server and other mux-registered
		// handlers are visible to subrequests.
		go func() {
			recorder := httptest.NewRecorder()
			thread.state.httpMux.ServeHTTP(recorder, httpReq)

			thread.state.eventChan <- &StateEvent{
				Type:   EventResumeThread,
				Thread: thread,
				Co:     issuingCo,
				ResumeValues: []interface{}{CaptureResponse{
					Status:  recorder.Code,
					Body:    recorder.Body.String(),
					Headers: recorder.Header(),
				}},
			}
		}()
	} else {
		// Fallback: no mux available (CLI mode, tests without mux).
		// Dispatch through the Lua event loop directly.
		var buf bytes.Buffer

		go func() {
			resp := make(chan *StateResponse, 1)
			thread.state.eventChan <- &StateEvent{
				Type:         EventRunEntryPoint,
				OutputWriter: &buf,
				Request:      req,
				Response:     resp,
			}

			result := <-resp

			capturedStatus := 200
			capturedBody := buf.String()
			var capturedHeaders http.Header

			if result.Error != nil {
				capturedStatus = 500
				capturedBody = result.Error.Error()
			} else if result.Thread != nil && result.Thread.request != nil {
				if result.Thread.request.ResponseStatus > 0 {
					capturedStatus = result.Thread.request.ResponseStatus
				}
				capturedHeaders = result.Thread.request.ResponseHeaders
			}

			thread.state.eventChan <- &StateEvent{
				Type:   EventResumeThread,
				Thread: thread,
				Co:     issuingCo,
				ResumeValues: []interface{}{CaptureResponse{
					Status:  capturedStatus,
					Body:    capturedBody,
					Headers: capturedHeaders,
				}},
			}
		}()
	}

	return C.GOLAPIS_PARK
}

//export golapis_sleep
func golapis_sleep(L *C.lua_State, yieldable C.int) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "sleep expects exactly one argument (seconds)")
		return 2
	}

	if C.lua_isnumber(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "sleep argument must be a number")
		return 2
	}

	seconds := float64(C.lua_tonumber(L, 1))
	maxSleepSeconds := float64(time.Duration(1<<63-1)) / float64(time.Second)
	if seconds < 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds > maxSleepSeconds {
		C.lua_pushnil(L)
		pushGoString(L, "sleep argument must be a valid non-negative duration")
		return 2
	}

	// Get the current thread
	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "sleep: could not find thread context")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	if debugEnabled {
		debugLog("sleep: co=%p seconds=%f", L, seconds)
	}

	if thread.state.timerSched == nil {
		C.lua_pushnil(L)
		pushGoString(L, "timer scheduler is not running")
		return 2
	}
	// Checked before the entry exists: a failed yield must not leave one
	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}
	// thread.kill or request abort drops the entry instead of leaving it in
	// the heap until it fires
	entry := thread.state.timerSched.addResume(&StateEvent{
		Type:         EventResumeThread,
		Thread:       thread,
		Co:           issuingCo,
		ResumeValues: nil, // sleep returns nothing
		Response:     nil, // no response needed for internal events
	}, time.Duration(seconds*float64(time.Second)))
	if entry == nil {
		C.lua_pushnil(L)
		pushGoString(L, "timer scheduler is not running")
		return 2
	}
	issuingCo.pendingIO = entry

	return C.GOLAPIS_PARK
}

//export golapis_exit
func golapis_exit(L *C.lua_State, yieldable C.int) C.int {
	// Get optional status code (default 0 = 200 OK)
	status := 0
	if C.lua_gettop(L) >= 1 {
		if C.lua_isnumber(L, 1) == 0 {
			pushGoString(L, "exit status must be a number")
			return C.GOLAPIS_RAISE
		}
		status = int(C.lua_tonumber(L, 1))
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		pushGoString(L, "exit: could not find thread context")
		return C.GOLAPIS_RAISE
	}

	// Only allow in HTTP request context
	if thread.request == nil {
		pushGoString(L, "exit can only be called from HTTP request context")
		return C.GOLAPIS_RAISE
	}

	// Validate status (0 means default, or 100-599)
	if status != 0 && (status < 100 || status > 599) {
		pushGoString(L, fmt.Sprintf("invalid exit status: %d", status))
		return C.GOLAPIS_RAISE
	}

	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}

	// Set response status if headers not sent
	if !thread.request.HeadersSent {
		if status >= 100 && status <= 599 {
			thread.request.ResponseStatus = status
		}
	}

	thread.exited = true
	thread.exitCode = status

	return C.GOLAPIS_PARK
}

//export golapis_coroutine_create
func golapis_coroutine_create(L *C.lua_State) C.int {
	if C.lua_gettop(L) < 1 || C.lua_isfunction_wrapper(L, 1) == 0 {
		pushGoString(L, "coroutine.create expects a function")
		return -1
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushnil(L)
		pushGoString(L, "coroutine.create: no thread context")
		return 2
	}

	gls := thread.state
	co := C.lua_newthread(gls.luaState)
	if co == nil {
		C.lua_pushnil(L)
		pushGoString(L, "coroutine.create: failed to create coroutine")
		return 2
	}

	coRef := C.luaL_ref_wrapper(gls.luaState, C.LUA_REGISTRYINDEX)

	// Move entry function onto coroutine stack
	C.lua_pushvalue(L, 1)
	C.lua_xmove(L, co, 1)

	thread.registerCoroutine(co, coRef)
	if debugEnabled {
		debugLog("coroutine.create: co=%p parent=%p", co, thread.curCo.co)
	}

	// Return coroutine object to caller
	C.lua_rawgeti_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, coRef)
	C.lua_xmove(gls.luaState, L, 1)
	return 1
}

//export golapis_coroutine_resume
func golapis_coroutine_resume(L *C.lua_State, yieldable C.int) C.int {
	co := C.lua_tothread_wrapper(L, 1)
	if co == nil {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "coroutine expected")
		return 2
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "coroutine.resume: no thread context")
		return 2
	}

	coctx := thread.getCoCtx(co)
	if coctx == nil || coctx.status == coDead || coctx.status == coZombie {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "cannot resume dead coroutine")
		return 2
	}
	if coctx.isLight {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "attempt to resume a light thread")
		return 2
	}
	if coctx.status != coSuspended {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "cannot resume running coroutine")
		return 2
	}
	// Parked on an async op (reachable from a light thread): its completion
	// must be the thing that resumes it
	if coctx.asyncPending {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "cannot resume non-suspended coroutine")
		return 2
	}
	if !checkYieldable(L, yieldable) {
		return -1
	}

	parent := thread.curCo
	if parent == nil {
		C.lua_pushboolean(L, 0)
		pushGoString(L, "coroutine.resume: no parent coroutine")
		return 2
	}

	if debugEnabled {
		debugLog("coroutine.resume: parent=%p target=%p nargs=%d", parent.co, coctx.co, C.lua_gettop(L)-1)
	}

	coctx.parent = parent
	parent.status = coNormal
	thread.curCo = coctx
	thread.coOp = coOpUserResume

	// Yield with resume args (excluding the coroutine) in C wrapper
	return -2
}

//export golapis_coroutine_yield
func golapis_coroutine_yield(L *C.lua_State, yieldable C.int) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		pushGoString(L, "attempt to yield from outside a coroutine")
		return -1
	}

	if !checkYieldable(L, yieldable) {
		return -1
	}

	// From the entry coroutine or a light thread, yield() is a scheduler
	// yield: other posted threads get to run, then this one continues
	coctx := thread.getCoCtx(L)
	if coctx != nil && (coctx == thread.entryCo || coctx.isLight) {
		if debugEnabled {
			debugLog("coroutine.yield: scheduler yield co=%p", L)
		}
		thread.coOp = coOpSchedYield
		return -3
	}

	if debugEnabled {
		debugLog("coroutine.yield: co=%p nrets=%d", L, C.lua_gettop(L))
	}

	thread.coOp = coOpUserYield
	return -2
}

//export golapis_coroutine_status
func golapis_coroutine_status(L *C.lua_State) C.int {
	co := C.lua_tothread_wrapper(L, 1)
	if co == nil {
		pushGoString(L, "coroutine expected")
		return -1
	}

	thread := getLuaThreadFromRegistry(L)
	if thread == nil {
		pushGoString(L, "dead")
		return 1
	}

	coctx := thread.getCoCtx(co)
	if coctx == nil {
		pushGoString(L, "dead")
		return 1
	}

	status := coctx.status
	if thread.curCo != nil && thread.curCo.co == co && status != coDead {
		status = coRunning
	}

	switch status {
	case coRunning:
		pushGoString(L, "running")
	case coSuspended:
		pushGoString(L, "suspended")
	case coNormal:
		pushGoString(L, "normal")
	case coZombie:
		pushGoString(L, "zombie")
	default:
		pushGoString(L, "dead")
	}
	return 1
}

//export golapis_coroutine_running
func golapis_coroutine_running(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	isMain := C.lua_pushthread_wrapper(L)
	if thread != nil && thread.entryCo != nil && thread.entryCo.co == L {
		isMain = 1
	}
	C.lua_pushboolean(L, isMain)
	return 2
}

//export golapis_now
func golapis_now(L *C.lua_State) C.int {
	now := float64(time.Now().UnixNano()) / 1e9
	C.lua_pushnumber(L, C.lua_Number(now))
	return 1
}

//export golapis_today
func golapis_today(L *C.lua_State) C.int {
	now := time.Now()
	dateStr := now.Format("2006-01-02")
	pushGoString(L, dateStr)
	return 1
}

//export golapis_time
func golapis_time(L *C.lua_State) C.int {
	seconds := time.Now().Unix()
	C.lua_pushinteger(L, C.lua_Integer(seconds))
	return 1
}

//export golapis_req_start_time
func golapis_req_start_time(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushnil(L)
		return 1
	}

	startTime := float64(thread.request.StartTime().UnixNano()) / 1e9
	C.lua_pushnumber(L, C.lua_Number(startTime))
	return 1
}

//export golapis_req_http_version
func golapis_req_http_version(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushnil(L)
		return 1
	}

	r := thread.request.Request
	// ngx.req.http_version returns 0.9, 1.0, 1.1, 2, or 3
	version := float64(r.ProtoMajor)
	if r.ProtoMajor < 2 {
		version += float64(r.ProtoMinor) / 10
	}
	C.lua_pushnumber(L, C.lua_Number(version))
	return 1
}

//export golapis_send_headers
func golapis_send_headers(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushnil(L)
		pushGoString(L, "no request found")
		return 2
	}

	if w, ok := thread.outputWriter.(*headerFlushingWriter); ok {
		w.SendHeaders()
	} else {
		// Output is being captured (e.g. location.capture into a buffer);
		// there is no client to send to, but the headers are now committed.
		thread.request.HeadersSent = true
	}
	C.lua_pushinteger(L, 1)
	return 1
}

//export golapis_flush
func golapis_flush(L *C.lua_State) C.int {
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushnil(L)
		pushGoString(L, "no request found")
		return 2
	}

	if thread.request.Hijacked() {
		C.lua_pushnil(L)
		pushGoString(L, ErrRawSocketAcquired.Error())
		return 2
	}

	// The optional wait argument (ngx.flush(true)) is accepted but ignored.
	// Note: like say(), this writes on the event-loop goroutine, so a slow
	// client stalls the loop until the write completes or WriteTimeout fires.
	if w, ok := thread.outputWriter.(*headerFlushingWriter); ok {
		w.Flush()
	} else {
		thread.request.HeadersSent = true
	}
	C.lua_pushinteger(L, 1)
	return 1
}

//export golapis_headers_sent_get
func golapis_headers_sent_get(L *C.lua_State) C.int {
	// Stack: [golapis_table, "headers_sent"]
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		C.lua_pushboolean(L, 0)
		return 1
	}

	if thread.request.HeadersSent {
		C.lua_pushboolean(L, 1)
	} else {
		C.lua_pushboolean(L, 0)
	}
	return 1
}

//export golapis_escape_uri
func golapis_escape_uri(L *C.lua_State) C.int {
	nargs := int(C.lua_gettop(L))
	if nargs < 1 || nargs > 2 {
		C.lua_pushnil(L)
		pushGoString(L, "escape_uri expects 1 or 2 arguments")
		return 2
	}

	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "escape_uri: first argument must be a string")
		return 2
	}

	str := string(luaStringBytes(L, 1))

	// Default type is 2
	escapeType := 2
	if nargs == 2 {
		if C.lua_isnumber(L, 2) == 0 {
			C.lua_pushnil(L)
			pushGoString(L, "escape_uri: second argument must be a number")
			return 2
		}
		escapeType = int(C.lua_tonumber(L, 2))
		if escapeType != 0 && escapeType != 2 {
			C.lua_pushnil(L)
			pushGoString(L, "escape_uri: type must be 0 or 2")
			return 2
		}
	}

	result := escapeURI(str, escapeType)
	pushGoString(L, result)
	return 1
}

//export golapis_unescape_uri
func golapis_unescape_uri(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "unescape_uri expects exactly 1 argument")
		return 2
	}

	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "unescape_uri: argument must be a string")
		return 2
	}

	str := string(luaStringBytes(L, 1))
	result := unescapeURI(str)
	pushGoString(L, result)
	return 1
}

//export golapis_md5
func golapis_md5(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "md5 expects exactly 1 argument")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "md5: argument must be a string")
		return 2
	}
	data := luaStringBytes(L, 1)
	hash := md5.Sum(data)
	pushGoString(L, hex.EncodeToString(hash[:]))
	return 1
}

//export golapis_md5_bin
func golapis_md5_bin(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "md5_bin expects exactly 1 argument")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "md5_bin: argument must be a string")
		return 2
	}
	data := luaStringBytes(L, 1)
	hash := md5.Sum(data)
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&hash[0])), C.size_t(len(hash)))
	return 1
}

//export golapis_sha1_bin
func golapis_sha1_bin(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "sha1_bin expects exactly 1 argument")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "sha1_bin: argument must be a string")
		return 2
	}
	data := luaStringBytes(L, 1)
	hash := sha1.Sum(data)
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&hash[0])), C.size_t(len(hash)))
	return 1
}

//export golapis_hmac_sha1
func golapis_hmac_sha1(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 2 {
		C.lua_pushnil(L)
		pushGoString(L, "hmac_sha1 expects exactly 2 arguments (secret_key, str)")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "hmac_sha1: first argument (secret_key) must be a string")
		return 2
	}
	if C.lua_isstring(L, 2) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "hmac_sha1: second argument (str) must be a string")
		return 2
	}
	key := luaStringBytes(L, 1)
	data := luaStringBytes(L, 2)
	h := hmac.New(sha1.New, key)
	h.Write(data)
	digest := h.Sum(nil)
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&digest[0])), C.size_t(len(digest)))
	return 1
}

//export golapis_encode_base64
func golapis_encode_base64(L *C.lua_State) C.int {
	nargs := int(C.lua_gettop(L))
	if nargs < 1 || nargs > 2 {
		C.lua_pushnil(L)
		pushGoString(L, "encode_base64 expects 1 or 2 arguments")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "encode_base64: first argument must be a string")
		return 2
	}
	data := luaStringBytes(L, 1)

	noPadding := false
	if nargs == 2 && C.lua_toboolean(L, 2) != 0 {
		noPadding = true
	}

	var result string
	if noPadding {
		result = base64.RawStdEncoding.EncodeToString(data)
	} else {
		result = base64.StdEncoding.EncodeToString(data)
	}
	pushGoString(L, result)
	return 1
}

//export golapis_decode_base64
func golapis_decode_base64(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "decode_base64 expects exactly 1 argument")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "decode_base64: argument must be a string")
		return 2
	}
	str := string(luaStringBytes(L, 1))

	// Try with padding first, then without (nginx-lua accepts both)
	decoded, err := base64.StdEncoding.DecodeString(str)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(str)
	}
	if err != nil {
		C.lua_pushnil(L)
		return 1
	}
	if len(decoded) == 0 {
		C.lua_pushlstring(L, nil, 0)
		return 1
	}
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&decoded[0])), C.size_t(len(decoded)))
	return 1
}

//export golapis_decode_base64mime
func golapis_decode_base64mime(L *C.lua_State) C.int {
	if C.lua_gettop(L) != 1 {
		C.lua_pushnil(L)
		pushGoString(L, "decode_base64mime expects exactly 1 argument")
		return 2
	}
	if C.lua_isstring(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "decode_base64mime: argument must be a string")
		return 2
	}
	str := string(luaStringBytes(L, 1))

	// Filter out non-base64 characters (MIME allows whitespace and ignores invalid chars)
	filtered := filterBase64Chars(str)

	decoded, err := base64.StdEncoding.DecodeString(filtered)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(filtered)
	}
	if err != nil {
		C.lua_pushnil(L)
		return 1
	}
	if len(decoded) == 0 {
		C.lua_pushlstring(L, nil, 0)
		return 1
	}
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(&decoded[0])), C.size_t(len(decoded)))
	return 1
}

// filterBase64Chars removes non-base64 characters for MIME decoding
func filterBase64Chars(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') || c == '+' || c == '/' || c == '=' {
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

// Maximum recursion depth for table coercion to prevent stack overflow
const maxTableDepth = 100

// formatLuaNumber formats a number following nginx-lua conventions:
// - Integers within int32 range use decimal format
// - Others use %.14g format (14 significant digits)
func formatLuaNumber(num float64) string {
	// Check if it's an integer within int32 range
	intVal := int32(num)
	if num == float64(intVal) && num >= math.MinInt32 && num <= math.MaxInt32 {
		return strconv.FormatInt(int64(intVal), 10)
	}
	return strconv.FormatFloat(num, 'g', 14, 64)
}

// badArgError returns a user-facing error message for golapis functions.
func badArgError(argNum int, funcName, gotType string) string {
	return fmt.Sprintf("bad argument #%d to 'golapis.%s' (string, number, boolean, nil, golapis.null, or array table expected, got %s)", argNum, funcName, gotType)
}

func badLogArgError(argNum int, gotType string) string {
	return fmt.Sprintf("bad argument #%d to 'golapis.log' (string, number, boolean, nil, golapis.null, or table with __tostring expected, got %s)", argNum, gotType)
}

var logLevelNames = [...]string{
	"STDERR",
	"EMERG",
	"ALERT",
	"CRIT",
	"ERR",
	"WARN",
	"NOTICE",
	"INFO",
	"DEBUG",
}

// errMetamethodRaised reports that a metamethod raised and its error value was
// left on top of the stack for the caller to rethrow
var errMetamethodRaised = errors.New("metamethod raised")

func coerceLogValueToString(L *C.lua_State, idx C.int, argNum int) (string, error) {
	luaType := C.lua_type(L, idx)

	switch luaType {
	case C.LUA_TSTRING:
		return string(luaStringBytes(L, idx)), nil

	case C.LUA_TNUMBER:
		return formatLuaNumber(float64(C.lua_tonumber(L, idx))), nil

	case C.LUA_TBOOLEAN:
		if C.lua_toboolean(L, idx) != 0 {
			return "true", nil
		}
		return "false", nil

	case C.LUA_TNIL:
		return "nil", nil

	case C.LUA_TLIGHTUSERDATA:
		ptr := C.lua_touserdata_wrapper(L, idx)
		if ptr == nil {
			return "null", nil
		}
		return "", errors.New(badLogArgError(argNum, "lightuserdata"))

	case C.LUA_TTABLE:
		absIdx := luaAbsIndex(L, idx)
		cmeta := C.CString("__tostring")
		defer C.free(unsafe.Pointer(cmeta))
		switch C.golapis_callmeta(L, absIdx, cmeta) {
		case 0:
			return "", errors.New(badLogArgError(argNum, "table"))
		case -1:
			return "", errMetamethodRaised
		}
		defer C.lua_pop_wrapper(L, 1)
		if C.lua_isstring(L, -1) == 0 {
			return "", errors.New(badLogArgError(argNum, C.GoString(C.lua_typename(L, C.lua_type(L, -1)))))
		}
		return string(luaStringBytes(L, -1)), nil

	default:
		typeName := C.GoString(C.lua_typename(L, luaType))
		return "", errors.New(badLogArgError(argNum, typeName))
	}
}

//export golapis_log
func golapis_log(L *C.lua_State) C.int {
	if C.lua_gettop(L) < 1 || C.lua_isnumber(L, 1) == 0 {
		pushGoString(L, "bad argument #1 to 'golapis.log' (log level number expected)")
		return -1
	}

	level := int(C.lua_tonumber(L, 1))
	if level < 0 || level > 8 {
		pushGoString(L, fmt.Sprintf("bad log level: %d", level))
		return -1
	}

	buf := bufferPool.Get().(*bytes.Buffer)
	defer func() {
		buf.Reset()
		bufferPool.Put(buf)
	}()

	nargs := int(C.lua_gettop(L))
	for i := 2; i <= nargs; i++ {
		part, err := coerceLogValueToString(L, C.int(i), i)
		if err == errMetamethodRaised {
			return C.GOLAPIS_RETHROW
		}
		if err != nil {
			pushGoString(L, err.Error())
			return -1
		}
		buf.WriteString(part)
	}

	log.Printf("[lua] [%s] %s", logLevelNames[level], buf.String())
	return 0
}

// getOutputWriter returns the output writer for the current context
func getOutputWriter(L *C.lua_State) io.Writer {
	thread := getLuaThreadFromRegistry(L)
	if thread != nil && thread.outputWriter != nil {
		return thread.outputWriter
	}
	// Fallback for CLI mode or non-thread context
	gls := getLuaStateFromRegistry(L)
	if gls != nil {
		return gls.outputWriter
	}
	return nil
}

// validateArrayTable validates that the table at idx is array-style and returns the max key.
// Returns error if non-array keys are found.
func validateArrayTable(L *C.lua_State, idx C.int) (int, error) {
	maxKey := 0

	// Push nil to start iteration
	C.lua_pushnil(L)
	for C.lua_next_wrapper(L, idx) != 0 {
		// Stack: key at -2, value at -1

		// Check if key is a number
		if C.lua_type(L, -2) != C.LUA_TNUMBER {
			C.lua_pop_wrapper(L, 2) // pop key and value
			return 0, fmt.Errorf("non-array table found")
		}

		keyNum := float64(C.lua_tonumber(L, -2))
		keyInt := int(keyNum)

		// Check if key is a positive integer
		if float64(keyInt) != keyNum || keyInt < 1 {
			C.lua_pop_wrapper(L, 2)
			return 0, fmt.Errorf("non-array table found")
		}

		if keyInt > maxKey {
			maxKey = keyInt
		}

		// Pop value, keep key for next iteration
		C.lua_pop_wrapper(L, 1)
	}

	return maxKey, nil
}

// coerceTableToBytes converts an array-style table to bytes
func coerceTableToBytes(L *C.lua_State, idx C.int, buf *bytes.Buffer, depth int, argNum int, funcName string) error {
	if depth > maxTableDepth {
		return fmt.Errorf("table recursion too deep")
	}

	// Convert negative index to absolute
	if idx < 0 {
		idx = C.lua_gettop(L) + idx + 1
	}

	// Validate it's an array table and find max key
	maxKey, err := validateArrayTable(L, idx)
	if err != nil {
		return errors.New(badArgError(argNum, funcName, err.Error()))
	}

	if maxKey == 0 {
		// Empty table - nothing to output
		return nil
	}

	// Iterate 1 through maxKey
	for i := 1; i <= maxKey; i++ {
		C.lua_rawgeti_wrapper(L, idx, C.int(i))
		err := coerceValueToBytes(L, -1, buf, depth+1, argNum, funcName)
		C.lua_pop_wrapper(L, 1)
		if err != nil {
			return err
		}
	}

	return nil
}

// coerceValueToBytes converts the Lua value at stack index to bytes
// Returns error for unsupported types
func coerceValueToBytes(L *C.lua_State, idx C.int, buf *bytes.Buffer, depth int, argNum int, funcName string) error {
	luaType := C.lua_type(L, idx)

	switch luaType {
	case C.LUA_TSTRING:
		// Get string with length (handles embedded NULs)
		var strLen C.size_t
		cstr := C.lua_tolstring_wrapper(L, idx, &strLen)
		if cstr != nil {
			buf.Write(C.GoBytes(unsafe.Pointer(cstr), C.int(strLen)))
		}

	case C.LUA_TNUMBER:
		num := float64(C.lua_tonumber(L, idx))
		buf.WriteString(formatLuaNumber(num))

	case C.LUA_TBOOLEAN:
		if C.lua_toboolean(L, idx) != 0 {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}

	case C.LUA_TNIL:
		buf.WriteString("nil")

	case C.LUA_TLIGHTUSERDATA:
		// Check if it's NULL (golapis.null)
		ptr := C.lua_touserdata_wrapper(L, idx)
		if ptr == nil {
			buf.WriteString("null")
		} else {
			return errors.New(badArgError(argNum, funcName, "lightuserdata"))
		}

	case C.LUA_TTABLE:
		return coerceTableToBytes(L, idx, buf, depth, argNum, funcName)

	case C.LUA_TFUNCTION:
		return errors.New(badArgError(argNum, funcName, "function"))

	case C.LUA_TUSERDATA:
		return errors.New(badArgError(argNum, funcName, "userdata"))

	case C.LUA_TTHREAD:
		return errors.New(badArgError(argNum, funcName, "thread"))

	default:
		typeName := C.GoString(C.lua_typename(L, luaType))
		return errors.New(badArgError(argNum, funcName, typeName))
	}

	return nil
}

// golapisOutput is the shared implementation for say/print
func golapisOutput(L *C.lua_State, appendNewline bool, funcName string) C.int {
	writer := getOutputWriter(L)
	if writer == nil {
		// No output context - return success anyway (matches nginx-lua behavior)
		C.lua_pushinteger(L, 1)
		return 1
	}

	// Get buffer from pool to reduce allocations
	buf := bufferPool.Get().(*bytes.Buffer)
	defer func() {
		buf.Reset()
		bufferPool.Put(buf)
	}()

	// Process each argument
	nargs := int(C.lua_gettop(L))
	for i := 1; i <= nargs; i++ {
		err := coerceValueToBytes(L, C.int(i), buf, 0, i, funcName)
		if err != nil {
			C.lua_pushnil(L)
			pushGoString(L, err.Error())
			return 2
		}
	}

	// Append newline if say()
	if appendNewline {
		buf.WriteByte('\n')
	}

	// Write to output
	data := buf.Bytes()
	for len(data) > 0 {
		n, writeErr := writer.Write(data)
		if errors.Is(writeErr, ErrRawSocketAcquired) {
			C.lua_pushnil(L)
			pushGoString(L, writeErr.Error())
			return 2
		}
		if writeErr != nil {
			C.lua_pushnil(L)
			pushGoString(L, "failed to write to output")
			return 2
		}
		if n <= 0 {
			C.lua_pushnil(L)
			pushGoString(L, "failed to write to output")
			return 2
		}
		data = data[n:]
	}

	// Return 1 on success
	C.lua_pushinteger(L, 1)
	return 1
}

//export golapis_print
func golapis_print(L *C.lua_State) C.int {
	return golapisOutput(L, false, "print") // no newline
}

//export golapis_say
func golapis_say(L *C.lua_State) C.int {
	return golapisOutput(L, true, "say") // append newline
}

//export golapis_worker_exiting
func golapis_worker_exiting(L *C.lua_State) C.int {
	gls := getLuaStateFromRegistry(L)
	if gls != nil && gls.exiting.Load() {
		C.lua_pushboolean(L, 1)
	} else {
		C.lua_pushboolean(L, 0)
	}
	return 1
}

//export golapis_timer_at
func golapis_timer_at(L *C.lua_State) C.int {
	nargs := int(C.lua_gettop(L))

	// Validate: at least 2 arguments (delay, callback)
	if nargs < 2 {
		C.lua_pushnil(L)
		pushGoString(L, "expecting at least 2 arguments (delay, callback)")
		return 2
	}

	// Validate delay is a number
	if C.lua_isnumber(L, 1) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "delay must be a number")
		return 2
	}

	// Validate callback is a function (and not a C function)
	if C.lua_isfunction_wrapper(L, 2) == 0 {
		C.lua_pushnil(L)
		pushGoString(L, "callback must be a function")
		return 2
	}

	delay := float64(C.lua_tonumber(L, 1))
	if delay < 0 {
		C.lua_pushnil(L)
		pushGoString(L, "delay must be >= 0")
		return 2
	}
	maxTimerSeconds := float64(time.Duration(1<<63-1)) / float64(time.Second)
	if math.IsNaN(delay) || math.IsInf(delay, 0) || delay > maxTimerSeconds {
		C.lua_pushnil(L)
		pushGoString(L, "delay is not a valid duration")
		return 2
	}

	// Get the GolapisLuaState (we need the main Lua state, not the coroutine)
	gls := getLuaStateFromRegistry(L)
	if gls == nil {
		C.lua_pushnil(L)
		pushGoString(L, "timer.at: could not find golapis state")
		return 2
	}
	if gls.timerSched == nil {
		C.lua_pushnil(L)
		pushGoString(L, "timer scheduler is not running")
		return 2
	}
	if gls.exiting.Load() && delay > 0 {
		// ngx_lua's answer once the worker is exiting; recurring timers
		// that reschedule from their callback stop here. Zero-delay timers
		// are still allowed for deferred cleanup.
		C.lua_pushnil(L)
		pushGoString(L, "process exiting")
		return 2
	}

	// Recycled or fresh coroutine, pinned by coRef
	co, coRef := gls.acquireCoroutine()
	if co == nil {
		C.lua_pushnil(L)
		pushGoString(L, "failed to create timer coroutine")
		return 2
	}

	// Copy callback function to coroutine stack
	C.lua_pushvalue(L, 2) // Push callback onto current stack
	C.lua_xmove(L, co, 1) // Move to coroutine

	// Copy any additional arguments to coroutine stack
	for i := 3; i <= nargs; i++ {
		C.lua_pushvalue(L, C.int(i))
		C.lua_xmove(L, co, 1)
	}

	// Create PendingTimer
	timer := &PendingTimer{
		State: gls,
		CoRef: coRef,
		Co:    co,
	}

	// Add to pending timers set
	gls.timerMu.Lock()
	gls.pendingTimers[timer] = struct{}{}
	gls.timerMu.Unlock()

	// Track this timer in the wait group so Wait() blocks until timer completes
	gls.threadWg.Add(1)

	if !gls.timerSched.addTimer(timer, time.Duration(delay*float64(time.Second))) {
		// Stopped underneath us: undo the bookkeeping and refuse
		gls.discardTimer(timer)
		C.lua_pushnil(L)
		pushGoString(L, "timer scheduler is not running")
		return 2
	}

	if debugEnabled {
		debugLog("timer.at: created timer co=%p delay=%v", co, delay)
	}

	// Return true (success)
	C.lua_pushboolean(L, 1)
	return 1
}

//export golapis_timer_pending_count
func golapis_timer_pending_count(L *C.lua_State) C.int {
	gls := getLuaStateFromRegistry(L)
	if gls == nil {
		C.lua_pushinteger(L, 0)
		return 1
	}
	gls.timerMu.Lock()
	count := len(gls.pendingTimers)
	gls.timerMu.Unlock()
	C.lua_pushinteger(L, C.lua_Integer(count))
	return 1
}

//export golapis_timer_running_count
func golapis_timer_running_count(L *C.lua_State) C.int {
	gls := getLuaStateFromRegistry(L)
	if gls == nil {
		C.lua_pushinteger(L, 0)
		return 1
	}
	gls.timerMu.Lock()
	count := gls.runningTimers
	gls.timerMu.Unlock()
	C.lua_pushinteger(L, C.lua_Integer(count))
	return 1
}

// pushQueryArgsToLuaTable creates a Lua table from parsed query args.
// Groups multiple values for the same key into arrays.
// Args with empty keys are always skipped.
func pushQueryArgsToLuaTable(L *C.lua_State, args []queryArg) {
	argBuckets := make(map[string][]queryArg)
	for _, arg := range args {
		if arg.key == "" {
			continue
		}
		argBuckets[arg.key] = append(argBuckets[arg.key], arg)
	}

	b := AcquireBatch()
	defer ReleaseBatch(b)

	b.TableSized(0, len(argBuckets))

	for key, keyArgs := range argBuckets {
		if len(keyArgs) == 1 {
			// Single value: table[key] = val or table[key] = true
			b.String(key)
			if keyArgs[0].isBoolean {
				b.Bool(true)
			} else {
				b.String(keyArgs[0].value)
			}
			b.Set()
		} else {
			// Multiple values: table[key] = {val1, val2, ...}
			b.String(key)
			b.TableSized(len(keyArgs), 0)
			for i, arg := range keyArgs {
				if arg.isBoolean {
					b.Bool(true)
				} else {
					b.String(arg.value)
				}
				b.SetIndex(i + 1)
			}
			b.Set()
		}
	}

	b.Push(L)
}

//export golapis_req_get_uri_args
func golapis_req_get_uri_args(L *C.lua_State) C.int {
	// 0 means unlimited
	maxArgs := 100
	if C.lua_gettop(L) >= 1 && C.lua_isnumber(L, 1) != 0 {
		maxArgs = int(C.lua_tonumber(L, 1))
		if maxArgs < 0 {
			maxArgs = 100
		}
	}

	// Get current thread's HTTP request
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return nil (nginx-lua compatible behavior)
		C.lua_pushnil(L)
		return 1
	}

	queryArgs, truncated := parseURIArgs(thread.request.Request.URL.RawQuery, maxArgs)

	pushQueryArgsToLuaTable(L, queryArgs)

	// Return table and optional "truncated" error
	if truncated {
		pushGoString(L, "truncated")
		return 2
	}
	return 1
}

//export golapis_req_get_headers
func golapis_req_get_headers(L *C.lua_State) C.int {
	// 0 means unlimited
	maxHeaders := 100
	if C.lua_gettop(L) >= 1 && C.lua_isnumber(L, 1) != 0 {
		maxHeaders = int(C.lua_tonumber(L, 1))
		if maxHeaders < 0 {
			maxHeaders = 100
		}
	}

	// Get optional raw argument (default false)
	// When true: keep original header casing, no metamethod
	// When false: lowercase keys, add __index metamethod for normalized lookup
	raw := false
	if C.lua_gettop(L) >= 2 && C.lua_type(L, 2) == C.LUA_TBOOLEAN {
		raw = C.lua_toboolean(L, 2) != 0
	}

	// Get current thread's HTTP request
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return empty table (nginx-lua compatible behavior)
		C.lua_newtable_wrapper(L)
		return 1
	}

	req := thread.request.Request

	// Create result table
	C.lua_newtable_wrapper(L)

	// Count total header entries (each header line counts as 1)
	count := 0
	truncated := false

	// Collect headers into the table
	// Go's http.Header is map[string][]string where keys are canonicalized
	for name, values := range req.Header {
		if maxHeaders > 0 && count >= maxHeaders {
			truncated = true
			break
		}

		// Determine the key to use
		var key string
		if raw {
			key = name // Keep canonical form (e.g., "Content-Type")
		} else {
			key = strings.ToLower(name) // Normalize to lowercase
		}

		if len(values) == 1 {
			if maxHeaders > 0 && count >= maxHeaders {
				truncated = true
				break
			}
			// Push key
			pushGoString(L, key)
			// Single value - push as string
			pushGoString(L, values[0])
			C.lua_settable(L, -3)
			count++
		} else {
			if maxHeaders > 0 {
				remaining := maxHeaders - count
				if remaining <= 0 {
					truncated = true
					break
				}
				if remaining < len(values) {
					truncated = true
					values = values[:remaining]
				}
			}
			// Push key
			pushGoString(L, key)
			// Multiple values - push as array table
			C.lua_newtable_wrapper(L)
			for i, v := range values {
				C.lua_pushinteger(L, C.lua_Integer(i+1))
				pushGoString(L, v)
				C.lua_settable(L, -3)
			}
			C.lua_settable(L, -3)
			count += len(values)
		}
	}

	// Add Host header (Go moves it from Header to Request.Host)
	if req.Host != "" && (maxHeaders == 0 || count < maxHeaders) {
		var hostKey string
		if raw {
			hostKey = "Host"
		} else {
			hostKey = "host"
		}
		pushGoString(L, hostKey)
		pushGoString(L, req.Host)
		C.lua_settable(L, -3)
		count++
	} else if req.Host != "" && maxHeaders > 0 && count >= maxHeaders {
		truncated = true
	}

	// Add metamethod for normalized lookup (when raw=false)
	if !raw {
		// Call C helper that sets up metatable with __index for normalized header lookup
		C.setup_headers_metatable(L)
	}

	// Return table and optional "truncated" error
	if truncated {
		pushGoString(L, "truncated")
		return 2
	}
	return 1
}

//export golapis_req_headers_index
func golapis_req_headers_index(L *C.lua_State) C.int {
	// __index metamethod for normalized header lookup
	// Stack: [headers_table, key]
	if C.lua_isstring(L, 2) == 0 {
		C.lua_pushnil(L)
		return 1
	}

	key := C.GoString(C.lua_tostring_wrapper(L, 2))

	// Normalize: lowercase, replace underscores with hyphens
	normalized := strings.ToLower(strings.ReplaceAll(key, "_", "-"))

	// Do rawget with normalized key
	pushGoString(L, normalized)
	C.lua_rawget_wrapper(L, 1)

	return 1
}

//export golapis_req_read_body
func golapis_req_read_body(L *C.lua_State, yieldable C.int) C.int {
	// Read and cache the request body (required before calling get_post_args)
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return nil, error
		C.lua_pushnil(L)
		pushGoString(L, "no request found")
		return 2
	}
	issuingCo := thread.curCo // captured now; goroutines below must not read thread state

	req := thread.request

	pending := req.bodyPending
	if pending == nil {
		// Already read - return cached result without yielding
		if req.bodyRead {
			if req.bodyErr != nil {
				C.lua_pushnil(L)
				pushGoString(L, req.bodyErr.Error())
				return 2
			}
			return 0
		}

		// Once the raw socket owns the connection the body can't be read through
		// net/http anymore; both would be reading the same stream
		if req.Hijacked() {
			C.lua_pushnil(L)
			pushGoString(L, ErrRawSocketAcquired.Error())
			return 2
		}

		if req.Request.Body == nil {
			req.bodyRead = true
			return 0
		}

		// Check Content-Length header first for early rejection
		if req.maxBodySize > 0 && req.Request.ContentLength > req.maxBodySize {
			req.bodyRead = true
			req.Request.Body.Close()
			req.bodyErr = ErrBodyTooLarge
			C.lua_pushnil(L)
			pushGoString(L, req.bodyErr.Error())
			return 2
		}
	}

	if !checkYieldable(L, yieldable) {
		return C.GOLAPIS_RAISE
	}

	// The body is read off the event loop so a slow client can't stall the
	// VM. The first caller starts the read; a caller that arrives while it is
	// in flight waits on the same one. Each is resumed by its own event, so
	// the result reaches the waiters even if the coroutine that started the
	// read is killed.
	starting := pending == nil
	if starting {
		pending = &pendingBody{done: make(chan struct{})}
		req.bodyPending = pending
		req.bodyRead = true
	}
	body := req.Request.Body
	maxBodySize := req.maxBodySize
	go func() {
		if starting {
			pending.data, pending.err = readBodyLimited(body, maxBodySize)
			close(pending.done)
		} else {
			<-pending.done
		}
		var resumeValues []interface{}
		if pending.err != nil {
			resumeValues = []interface{}{nil, pending.err.Error()}
		}
		thread.state.eventChan <- &StateEvent{
			Type:         EventResumeThread,
			Thread:       thread,
			Co:           issuingCo,
			ResumeValues: resumeValues,
			// Runs on the event-loop goroutine, the only place the request
			// fields are written. Whichever waiter's event arrives first
			// commits; it runs for a stale event too.
			OnResume: func(event *StateEvent) {
				if req.bodyPending == pending {
					req.bodyData = pending.data
					req.bodyErr = pending.err
					req.bodyPending = nil
				}
			},
		}
	}()

	return C.GOLAPIS_PARK
}

//export golapis_req_get_body_data
func golapis_req_get_body_data(L *C.lua_State) C.int {
	// Get optional max_bytes argument (0 or nil means no limit)
	maxBytes := 0
	if C.lua_gettop(L) >= 1 && C.lua_isnumber(L, 1) != 0 {
		maxBytes = int(C.lua_tonumber(L, 1))
	}

	// Get current thread's HTTP request
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return nil
		C.lua_pushnil(L)
		return 1
	}

	// Check if body was read
	if !thread.request.BodyWasRead() {
		C.lua_pushnil(L)
		return 1
	}

	// Get the cached body
	bodyData := thread.request.GetBody()
	if bodyData == nil || len(bodyData) == 0 {
		// Empty body - return nil (nginx-lua compatible)
		C.lua_pushnil(L)
		return 1
	}

	// Apply max_bytes limit if specified
	if maxBytes > 0 && len(bodyData) > maxBytes {
		bodyData = bodyData[:maxBytes]
	}

	// Push body as string
	cdata := C.CBytes(bodyData)
	C.lua_pushlstring(L, (*C.char)(cdata), C.size_t(len(bodyData)))
	C.free(cdata)
	return 1
}

//export golapis_req_get_post_args
func golapis_req_get_post_args(L *C.lua_State) C.int {
	// 0 means unlimited
	maxArgs := 100
	if C.lua_gettop(L) >= 1 && C.lua_isnumber(L, 1) != 0 {
		maxArgs = int(C.lua_tonumber(L, 1))
	}

	// Get current thread's HTTP request
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return nil
		C.lua_pushnil(L)
		return 1
	}

	// Check if body was read
	if !thread.request.BodyWasRead() {
		C.lua_pushnil(L)
		pushGoString(L, "request body not read")
		return 2
	}

	// Get the cached body
	bodyData := thread.request.GetBody()
	if bodyData == nil {
		// Empty body - return empty table
		C.lua_newtable_wrapper(L)
		return 1
	}

	// Parse body as application/x-www-form-urlencoded
	postArgs, truncated := parseQueryString(string(bodyData), maxArgs)

	pushQueryArgsToLuaTable(L, postArgs)

	// Return table and optional "truncated" error
	if truncated {
		pushGoString(L, "truncated")
		return 2
	}
	return 1
}

//export golapis_debug_cancel_timers
func golapis_debug_cancel_timers(L *C.lua_State) C.int {
	gls := getLuaStateFromRegistry(L)
	if gls == nil {
		return 0
	}
	gls.CancelAllTimers() // premature cancel, callbacks fire
	return 0
}

//export golapis_debug_pending_timer_count
func golapis_debug_pending_timer_count(L *C.lua_State) C.int {
	gls := getLuaStateFromRegistry(L)
	if gls == nil {
		C.lua_pushinteger(L, 0)
		return 1
	}
	gls.timerMu.Lock()
	count := len(gls.pendingTimers)
	gls.timerMu.Unlock()
	C.lua_pushinteger(L, C.lua_Integer(count))
	return 1
}

// writeOutput writes output to buffer or writer
func (gls *GolapisLuaState) writeOutput(text string) {
	if gls.outputWriter != nil {
		gls.outputWriter.Write([]byte(text))
	} else {
		gls.outputBuffer.WriteString(text)
	}
}

// SetupGolapis initializes the golapis global table with exported functions
func (gls *GolapisLuaState) SetupGolapis() {
	gls.golapisRef = C.setup_golapis_global(gls.luaState)
	gls.setupSharedDicts()
	gls.injectCoroutineModule()
	if err := gls.runBootstrap(); err != nil {
		panic(fmt.Sprintf("failed to run bootstrap: %v", err))
	}
}

func (gls *GolapisLuaState) injectCoroutineModule() {
	C.setup_coroutine_module(gls.luaState)
}

// SetupArgTable creates the global arg table
// programName is typically os.Args[0], scriptPath is the script filename,
// and args are any additional arguments passed after the script name.
// The resulting arg table has:
//   - arg[-1] = programName
//   - arg[0] = scriptPath
//   - arg[1], arg[2], ... = args
func (gls *GolapisLuaState) SetupArgTable(programName, scriptPath string, args []string) {
	// Build argv array: [programName, scriptPath, args...]
	argc := 2 + len(args)
	argv := make([]*C.char, argc)

	argv[0] = C.CString(programName)
	defer C.free(unsafe.Pointer(argv[0]))
	argv[1] = C.CString(scriptPath)
	defer C.free(unsafe.Pointer(argv[1]))

	for i, arg := range args {
		argv[i+2] = C.CString(arg)
		defer C.free(unsafe.Pointer(argv[i+2]))
	}

	// argf=1 means arg[0] = scriptPath (index 1 in argv)
	C.create_arg_table(gls.luaState, &argv[0], C.int(argc), 1)
}

// runBootstrap executes the embedded bootstrap.lua with the golapis table as argument
func (gls *GolapisLuaState) runBootstrap() error {
	ccode := C.CString(luaBootstrap)
	defer C.free(unsafe.Pointer(ccode))

	if C.luaL_loadstring(gls.luaState, ccode) != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.lua_pop_wrapper(gls.luaState, 1)
		return errors.New(errMsg)
	}

	// Push golapis table from registry as argument
	C.lua_rawgeti_wrapper(gls.luaState, C.LUA_REGISTRYINDEX, gls.golapisRef)

	// Set _http_src on golapis table for bootstrap to load
	pushGoString(gls.luaState, httpLua)
	chttpSrc := C.CString("_http_src")
	defer C.free(unsafe.Pointer(chttpSrc))
	C.lua_setfield(gls.luaState, -2, chttpSrc)

	// Call bootstrap with 1 arg (golapis), 0 returns
	if C.lua_pcall(gls.luaState, 1, 0, 0) != 0 {
		errMsg := C.GoString(C.lua_tostring_wrapper(gls.luaState, -1))
		C.lua_pop_wrapper(gls.luaState, 1)
		return errors.New(errMsg)
	}

	return nil
}

// checkYieldable reports whether the coroutine can yield from here. A yield
// across a C-call boundary (e.g. inside a string.gsub callback) raises
// instead, so bindings that set scheduler state before yielding must check
// first or the state would outlive the failed yield. The C wrapper passes
// lua_isyieldable(L) in, which avoids a cgo round trip. On failure the error
// message is pushed.
func checkYieldable(L *C.lua_State, yieldable C.int) bool {
	if yieldable != 0 {
		return true
	}
	pushGoString(L, "attempt to yield across C-call boundary")
	return false
}

// hasMetatable reports whether the value at idx carries the registry
// metatable called name, which is what identifies a userdata's Go type: the
// ID stored in it means nothing to another type's registry.
func hasMetatable(L *C.lua_State, idx C.int, name *C.char) bool {
	if C.lua_getmetatable(L, idx) == 0 {
		return false
	}
	C.luaL_getmetatable_wrapper(L, name)
	same := C.lua_rawequal(L, -1, -2) != 0
	C.lua_pop_wrapper(L, 2)
	return same
}

// pushGoString pushes a Go string to the Lua stack without allocating a C string.
// Uses lua_pushlstring with direct pointer access for better performance (~70ns savings).
func pushGoString(L *C.lua_State, s string) {
	if len(s) == 0 {
		C.lua_pushlstring(L, nil, 0)
		return
	}
	C.lua_pushlstring(L, (*C.char)(unsafe.Pointer(unsafe.StringData(s))), C.size_t(len(s)))
}

// luaStringBytes returns a copy of the Lua string at idx, preserving embedded NULs.
func luaStringBytes(L *C.lua_State, idx C.int) []byte {
	var strLen C.size_t
	cstr := C.lua_tolstring_wrapper(L, idx, &strLen)
	if cstr == nil {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(cstr), C.int(strLen))
}

//export golapis_var_index
func golapis_var_index(L *C.lua_State) C.int {
	// Stack: [var_table, key]
	// When __index metamethod is called with a function, Lua passes:
	//   arg 1: the table being indexed
	//   arg 2: the key

	if C.lua_isstring(L, 2) == 0 {
		C.lua_pushnil(L)
		return 1
	}

	key := C.GoString(C.lua_tostring_wrapper(L, 2))

	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		errMsg := C.CString("golapis.var can only be used in HTTP request context")
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	value := resolveVar(thread.request, key)
	if value == nil {
		C.lua_pushnil(L)
	} else {
		pushGoString(L, *value)
	}
	return 1
}

// resolveVar resolves an nginx-style variable name to its value from the HTTP request.
// Returns nil if the variable is not set or not applicable.
func resolveVar(req *GolapisRequest, key string) *string {
	var result string
	httpReq := req.Request

	switch key {
	case "request_method":
		result = httpReq.Method

	case "request_uri":
		result = originalRequestURI(httpReq)

	case "uri", "document_uri":
		result, _ = normalizeURIPath(httpReq.URL.Path)

	case "is_args":
		if httpReq.URL.RawQuery != "" {
			result = "?"
		}

	case "server_protocol":
		result = httpReq.Proto

	case "content_type":
		result = httpReq.Header.Get("Content-Type")
		if result == "" {
			return nil
		}

	case "content_length":
		result = httpReq.Header.Get("Content-Length")
		if result == "" {
			// A request built in-process may carry the length without the header
			if httpReq.ContentLength <= 0 {
				return nil
			}
			result = strconv.FormatInt(httpReq.ContentLength, 10)
		}

	case "request_body":
		if !req.BodyWasRead() {
			return nil
		}
		bodyData := req.GetBody()
		if bodyData == nil {
			return nil
		}
		result = string(bodyData)

	case "scheme":
		if httpReq.TLS != nil {
			result = "https"
		} else {
			result = "http"
		}

	case "server_port":
		_, port, err := net.SplitHostPort(httpReq.Host)
		if err != nil {
			if httpReq.TLS != nil {
				result = "443"
			} else {
				result = "80"
			}
		} else {
			result = port
		}

	case "server_addr":
		// Server address requires additional plumbing from http.Server
		return nil

	case "remote_addr":
		host, _, err := net.SplitHostPort(httpReq.RemoteAddr)
		if err != nil {
			result = httpReq.RemoteAddr
		} else {
			result = host
		}

	case "host":
		host, _, err := net.SplitHostPort(httpReq.Host)
		if err != nil {
			result = httpReq.Host
		} else {
			result = host
		}

	case "args", "query_string":
		if httpReq.URL.RawQuery == "" {
			return nil
		}
		result = httpReq.URL.RawQuery

	default:
		// Check for http_* pattern (header access)
		if strings.HasPrefix(key, "http_") {
			headerName := http.CanonicalHeaderKey(strings.ReplaceAll(key[5:], "_", "-"))
			// Go's http.Request moves Host header to req.Host, not req.Header
			if headerName == "Host" {
				if httpReq.Host == "" {
					return nil
				}
				result = httpReq.Host
			} else {
				headerValue := httpReq.Header.Get(headerName)
				if headerValue == "" {
					return nil
				}
				result = headerValue
			}
		} else if len(key) > 4 && strings.HasPrefix(key, "arg_") {
			value, ok := rawQueryArg(httpReq.URL.RawQuery, key[4:])
			if !ok {
				return nil
			}
			result = value
		} else {
			return nil
		}
	}

	return &result
}

// normalizeHeaderName converts underscore to hyphen and canonicalizes the header name.
// This matches ngx.header behavior where content_type becomes Content-Type.
func normalizeHeaderName(key string) string {
	return http.CanonicalHeaderKey(strings.ReplaceAll(key, "_", "-"))
}

// singleValueHeaders lists headers that should only have a single value.
// When setting these headers with a table, only the last value is used.
var singleValueHeaders = map[string]bool{
	"Content-Type":                true,
	"Content-Length":              true,
	"Content-Encoding":            true,
	"Content-Language":            true,
	"Content-Location":            true,
	"Content-Md5":                 true,
	"Content-Range":               true,
	"Location":                    true,
	"Last-Modified":               true,
	"Etag":                        true,
	"Accept-Ranges":               true,
	"Age":                         true,
	"Server":                      true,
	"Retry-After":                 true,
	"Www-Authenticate":            true,
	"Proxy-Authenticate":          true,
	"Transfer-Encoding":           true,
	"Content-Disposition":         true,
	"Access-Control-Max-Age":      true,
	"Access-Control-Allow-Origin": true,
}

//export golapis_header_newindex
func golapis_header_newindex(L *C.lua_State) C.int {
	// Stack: [header_table, key, value]
	// When __newindex metamethod is called, Lua passes:
	//   arg 1: the table being indexed
	//   arg 2: the key
	//   arg 3: the value being assigned
	//
	// Returns -1 with error message on stack to signal error to C wrapper

	// Validate key is a string
	if C.lua_isstring(L, 2) == 0 {
		errMsg := C.CString("header name must be a string")
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	key := C.GoString(C.lua_tostring_wrapper(L, 2))
	headerName := normalizeHeaderName(key)

	// Get thread context
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		errMsg := C.CString("golapis.header can only be used in HTTP request context")
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	// Check if headers have already been sent
	if thread.request.HeadersSent {
		errMsg := C.CString(fmt.Sprintf("attempt to set header '%s' after headers have been sent", headerName))
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	valueType := C.lua_type(L, 3)

	switch valueType {
	case C.LUA_TNIL:
		// nil clears the header
		thread.request.ResponseHeaders.Del(headerName)

	case C.LUA_TSTRING:
		// Single string value
		value := C.GoString(C.lua_tostring_wrapper(L, 3))
		thread.request.ResponseHeaders.Set(headerName, value)

	case C.LUA_TTABLE:
		// Table value - can be multiple values or empty (to clear)
		// First, check if it's empty
		C.lua_pushnil(L)
		if C.lua_next_wrapper(L, 3) == 0 {
			// Empty table - clear the header
			thread.request.ResponseHeaders.Del(headerName)
		} else {
			// Non-empty table - pop the key/value we just pushed
			C.lua_pop_wrapper(L, 2)

			// Clear existing values
			thread.request.ResponseHeaders.Del(headerName)

			// Get max key to iterate properly
			maxKey, err := validateArrayTable(L, 3)
			if err != nil {
				errMsg := C.CString("header value table must be an array")
				defer C.free(unsafe.Pointer(errMsg))
				C.lua_pushstring(L, errMsg)
				return -1
			}

			// For single-value headers, only use the last value
			if singleValueHeaders[headerName] {
				// Get the last value
				C.lua_rawgeti_wrapper(L, 3, C.int(maxKey))
				if C.lua_isstring(L, -1) != 0 {
					value := C.GoString(C.lua_tostring_wrapper(L, -1))
					thread.request.ResponseHeaders.Set(headerName, value)
				}
				C.lua_pop_wrapper(L, 1)
			} else {
				// Multi-value header - add all values
				for i := 1; i <= maxKey; i++ {
					C.lua_rawgeti_wrapper(L, 3, C.int(i))
					if C.lua_isstring(L, -1) != 0 {
						value := C.GoString(C.lua_tostring_wrapper(L, -1))
						thread.request.ResponseHeaders.Add(headerName, value)
					}
					C.lua_pop_wrapper(L, 1)
				}
			}
		}

	default:
		// Convert other types to string
		typeName := C.GoString(C.lua_typename(L, valueType))
		errMsg := C.CString(fmt.Sprintf("header value must be a string, table, or nil (got %s)", typeName))
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	return 0
}

//export golapis_header_index
func golapis_header_index(L *C.lua_State) C.int {
	// Stack: [header_table, key]
	// When __index metamethod is called, Lua passes:
	//   arg 1: the table being indexed
	//   arg 2: the key

	// Validate key is a string
	if C.lua_isstring(L, 2) == 0 {
		C.lua_pushnil(L)
		return 1
	}

	key := C.GoString(C.lua_tostring_wrapper(L, 2))
	headerName := normalizeHeaderName(key)

	// Get thread context
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		errMsg := C.CString("golapis.header can only be used in HTTP request context")
		defer C.free(unsafe.Pointer(errMsg))
		C.lua_pushstring(L, errMsg)
		return -1
	}

	values := thread.request.ResponseHeaders[headerName]
	if len(values) == 0 {
		C.lua_pushnil(L)
		return 1
	}

	if len(values) == 1 {
		// Single value - return as string
		pushGoString(L, values[0])
		return 1
	}

	// Multiple values - return as table
	C.lua_newtable_wrapper(L)
	for i, v := range values {
		C.lua_pushinteger(L, C.lua_Integer(i+1))
		pushGoString(L, v)
		C.lua_settable(L, -3)
	}
	return 1
}

//export golapis_status_get
func golapis_status_get(L *C.lua_State) C.int {
	// Stack: [golapis_table, "status"]
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		// Not in HTTP context - return 0 (ngx behavior)
		C.lua_pushinteger(L, 0)
		return 1
	}

	C.lua_pushinteger(L, C.lua_Integer(thread.request.ResponseStatus))
	return 1
}

//export golapis_status_set
func golapis_status_set(L *C.lua_State) C.int {
	// Stack: [golapis_table, "status", value]
	thread := getLuaThreadFromRegistry(L)
	if thread == nil || thread.request == nil {
		pushGoString(L, "golapis.status can only be set in HTTP request context")
		return -1
	}

	// Check if headers already sent
	if thread.request.HeadersSent {
		pushGoString(L, "attempt to set status after response headers have been sent")
		return -1
	}

	// Get value from stack position 3
	var status int

	switch C.lua_type(L, 3) {
	case C.LUA_TNUMBER:
		status = int(C.lua_tonumber(L, 3))
	case C.LUA_TSTRING:
		// Auto-convert string to number
		statusStr := C.GoString(C.lua_tostring_wrapper(L, 3))
		var err error
		status, err = strconv.Atoi(statusStr)
		if err != nil {
			pushGoString(L, fmt.Sprintf("invalid status code: %s", statusStr))
			return -1
		}
	default:
		typeName := C.GoString(C.lua_typename(L, C.lua_type(L, 3)))
		pushGoString(L, fmt.Sprintf("status must be a number or string (got %s)", typeName))
		return -1
	}

	// Validate range (RFC 7230: 3-digit integer)
	if status < 100 || status > 999 {
		pushGoString(L, fmt.Sprintf("invalid status code: %d (must be 100-999)", status))
		return -1
	}

	thread.request.ResponseStatus = status
	return 0
}
