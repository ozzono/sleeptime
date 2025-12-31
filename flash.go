package main

import (
	"time"
	"unsafe"
)

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <stdlib.h>
#include <unistd.h>

void flashRed(int durationMs) {
    Display *dpy = XOpenDisplay(NULL);
    if (!dpy) return;

    int screen = DefaultScreen(dpy);
    Window root = RootWindow(dpy, screen);
    int width = DisplayWidth(dpy, screen);
    int height = DisplayHeight(dpy, screen);

    XSetWindowAttributes attrs;
    attrs.override_redirect = True;
    attrs.background_pixel = 0xFF0000; // Red

    Window win = XCreateWindow(dpy, root, 0, 0, width, height, 0,
        CopyFromParent, InputOutput, CopyFromParent,
        CWOverrideRedirect | CWBackPixel, &attrs);

    XMapWindow(dpy, win);
    XFlush(dpy);

    // Sleep for duration
    usleep(durationMs * 1000);

    XDestroyWindow(dpy, win);
    XCloseDisplay(dpy);
}
*/
import "C"

func flashRedScreen(duration time.Duration) {
	C.flashRed(C.int(duration.Milliseconds()))
}

// Dummy usage to avoid unused import error
var _ = unsafe.Pointer(nil)
