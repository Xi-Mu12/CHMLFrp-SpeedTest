//go:build linux

package main

/*
#cgo linux pkg-config: gtk+-3.0
#include <gtk/gtk.h>

static gboolean chml_quit_main_loop(gpointer data) {
	gtk_main_quit();
	return G_SOURCE_REMOVE;
}

static void chml_schedule_quit_main_loop(void) {
	g_idle_add(chml_quit_main_loop, NULL);
}
*/
import "C"

import (
	"context"
	"os"
)

// Wails 在 Linux 上的默认 Quit 会在非 GTK 主线程直接调用 gtk_main_quit，
// 属于跨线程操作 GTK。这里通过 g_idle_add 把退出请求投递到 GTK 主循环线程。
const wailsDefaultQuitSafe = false

// quitApplication 请求 GTK 主循环在主线程安全退出。
func quitApplication(ctx context.Context) {
	if ctx == nil {
		os.Exit(0)
	}
	C.chml_schedule_quit_main_loop()
}
