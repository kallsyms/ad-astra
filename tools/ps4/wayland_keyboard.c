/* Persistent ordinary keyboard pulses for the owned Sway trial. */
#define _GNU_SOURCE
#include <errno.h>
#include <linux/input-event-codes.h>
#include <poll.h>
#include <signal.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <time.h>
#include <unistd.h>
#include <wayland-client.h>
#include <xkbcommon/xkbcommon.h>

/* The virtual-keyboard v1 requests used by wtype. */
static const struct wl_message keyboard_requests[] = {
    {"keymap", "uhu", NULL}, {"key", "uuu", NULL},
    {"modifiers", "uuuu", NULL}, {"destroy", "", NULL},
};
static const struct wl_interface keyboard_interface = {
    "zwp_virtual_keyboard_v1", 1, 4, keyboard_requests, 0, NULL,
};
static const struct wl_interface *create_types[] = {&wl_seat_interface, &keyboard_interface};
static const struct wl_message manager_requests[] = {{"create_virtual_keyboard", "on", create_types}};
static const struct wl_interface manager_interface = {
    "zwp_virtual_keyboard_manager_v1", 1, 1, manager_requests, 0, NULL,
};

struct session {
    struct wl_display *display;
    struct wl_seat *seat;
    struct wl_proxy *manager;
    struct wl_proxy *keyboard;
};

static volatile sig_atomic_t stopping;

static void stop(int signal_number) {
    (void)signal_number;
    stopping = 1;
}

static uint64_t milliseconds(void) {
    struct timespec time;
    clock_gettime(CLOCK_MONOTONIC, &time);
    return (uint64_t)time.tv_sec * 1000 + time.tv_nsec / 1000000;
}

static void global(void *data, struct wl_registry *registry, uint32_t name,
                   const char *interface, uint32_t version) {
    (void)version;
    struct session *session = data;
    if (strcmp(interface, wl_seat_interface.name) == 0 && !session->seat)
        session->seat = wl_registry_bind(registry, name, &wl_seat_interface, 1);
    if (strcmp(interface, manager_interface.name) == 0 && !session->manager)
        session->manager = wl_registry_bind(registry, name, &manager_interface, 1);
}

static void remove_global(void *data, struct wl_registry *registry, uint32_t name) {
    (void)data;
    (void)registry;
    (void)name;
}

static const struct wl_registry_listener listener = {global, remove_global};

static bool install_keymap(struct session *session) {
    struct xkb_context *context = xkb_context_new(XKB_CONTEXT_NO_FLAGS);
    if (!context)
        return false;
    const struct xkb_rule_names rules = {.rules = "evdev", .model = "pc105", .layout = "us"};
    struct xkb_keymap *keymap = xkb_keymap_new_from_names(context, &rules, XKB_KEYMAP_COMPILE_NO_FLAGS);
    char *text = keymap ? xkb_keymap_get_as_string(keymap, XKB_KEYMAP_FORMAT_TEXT_V1) : NULL;
    if (keymap)
        xkb_keymap_unref(keymap);
    xkb_context_unref(context);
    if (!text)
        return false;
    const size_t size = strlen(text) + 1;
    const int fd = memfd_create("d1-pulse-keymap", MFD_CLOEXEC);
    bool valid = fd >= 0 && write(fd, text, size) == (ssize_t)size;
    free(text);
    if (valid) {
        wl_proxy_marshal_flags(session->keyboard, 0, NULL, 1, 0,
                               WL_KEYBOARD_KEYMAP_FORMAT_XKB_V1, fd, (uint32_t)size);
        valid = wl_display_roundtrip(session->display) >= 0;
    }
    if (fd >= 0)
        close(fd);
    return valid;
}

static uint32_t keycode(char key) {
    switch (key) {
    case 'w': return KEY_W;
    case 'a': return KEY_A;
    case 's': return KEY_S;
    case 'd': return KEY_D;
    case 'v': return KEY_V;
    case 'j': return KEY_J;
    case 'l': return KEY_L;
    case 'n': return KEY_N;
    default: return 0;
    }
}

static void key_event(struct session *session, uint32_t key, uint32_t state) {
    wl_proxy_marshal_flags(session->keyboard, 1, NULL, 1, 0,
                           (uint32_t)milliseconds(), key, state);
}

static bool wait_hold(struct session *session, uint64_t end) {
    struct pollfd fds[] = {
        {.fd = STDIN_FILENO, .events = POLLIN},
        {.fd = wl_display_get_fd(session->display)},
    };
    while (!stopping) {
        const uint64_t now = milliseconds();
        if (now >= end)
            return true;
        const uint64_t remaining = end - now;
        const int result = poll(fds, 2, remaining < 25 ? (int)remaining : 25);
        if (result > 0 || (result < 0 && errno != EINTR))
            return false;
    }
    return false;
}

static bool pulse(struct session *session, uint32_t key, unsigned duration, bool sprint) {
    const uint32_t pressed = WL_KEYBOARD_KEY_STATE_PRESSED;
    const uint32_t released = WL_KEYBOARD_KEY_STATE_RELEASED;
    const uint64_t started = milliseconds();
    key_event(session, key, pressed);
    if (sprint)
        key_event(session, KEY_X, pressed);
    bool ready = wl_display_flush(session->display) >= 0;
    if (sprint) {
        ready = ready && wait_hold(session, started + 100);
        key_event(session, KEY_X, released);
        ready = wl_display_flush(session->display) >= 0 && ready;
    }
    ready = ready && wait_hold(session, started + duration);
    key_event(session, key, released);
    if (wl_display_flush(session->display) < 0 || !ready)
        return false;
    return wl_display_roundtrip(session->display) >= 0 &&
           wait_hold(session, milliseconds() + 120);
}

int main(void) {
    const struct sigaction action = {.sa_handler = stop};
    sigaction(SIGINT, &action, NULL);
    sigaction(SIGTERM, &action, NULL);
    sigaction(SIGHUP, &action, NULL);
    signal(SIGPIPE, SIG_IGN);
    struct session session = {.display = wl_display_connect(NULL)};
    if (!session.display) {
        fputs("Wayland display unavailable\n", stderr);
        return 1;
    }

    int status = 1;
    struct wl_registry *registry = wl_display_get_registry(session.display);
    wl_registry_add_listener(registry, &listener, &session);
    if (wl_display_roundtrip(session.display) < 0 || !session.seat || !session.manager) {
        fputs("Wayland seat or virtual keyboard unavailable\n", stderr);
        goto cleanup;
    }
    session.keyboard = wl_proxy_marshal_flags(session.manager, 0, &keyboard_interface,
                                              1, 0, session.seat, NULL);
    if (!session.keyboard || !install_keymap(&session) ||
        !wait_hold(&session, milliseconds() + 700))
        goto cleanup;
    setvbuf(stdin, NULL, _IONBF, 0);
    if (puts("READY") == EOF || fflush(stdout) == EOF)
        goto cleanup;

    char line[64];
    while (!stopping && fgets(line, sizeof(line), stdin)) {
        char key, extra;
        unsigned duration, sprint;
        if (!strchr(line, '\n') || sscanf(line, "%c %u %u %c", &key, &duration, &sprint, &extra) != 3 ||
            !keycode(key) || duration == 0 || duration > 2000 || sprint > 1 ||
            (sprint && (key != 'w' || duration <= 100))) {
            fputs("invalid bounded key pulse\n", stderr);
            goto cleanup;
        }
        if (!pulse(&session, keycode(key), duration, sprint) ||
            puts("RELEASED") == EOF || fflush(stdout) == EOF)
            goto cleanup;
    }
    status = 0;

cleanup:
    if (session.keyboard)
        wl_proxy_marshal_flags(session.keyboard, 3, NULL, 1, WL_MARSHAL_FLAG_DESTROY);
    if (session.manager)
        wl_proxy_destroy(session.manager);
    if (session.seat)
        wl_seat_destroy(session.seat);
    wl_registry_destroy(registry);
    wl_display_flush(session.display);
    wl_display_disconnect(session.display);
    return status;
}
