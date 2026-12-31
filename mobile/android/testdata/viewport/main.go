//go:build android && cgo

// Build and launch .TailNativeActivity on an API 30+ test device. Look for
// ViewportCheck PASS. Configuration changes are confined to the test process.
//
//	go run ./cmd/tailnative-android -pkg ./mobile/android/testdata/viewport -id dev.tailnative.viewportcheck -out dist/android/viewport/check.apk
package main

/*
#include <jni.h>
#include <stdlib.h>
static jstring frame(JNIEnv *env, const char *s) {
    return (*env)->NewStringUTF(env, s);
}
*/
import "C"

import (
	"unsafe"

	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/mobile/android"
)

func main() {}

var session mobile.Session

const html = `<div class="flex flex-col">
<label class="text-xl">Mg</label>
<input class="text-xl" value="abc" />
<div class="w-10 h-8"></div>
<button class="text-xl">Ok</button>
</div>`

//export Java_dev_tailnative_viewportcheck_TailNativeActivity_frame
func Java_dev_tailnative_viewportcheck_TailNativeActivity_frame(env *C.JNIEnv, self C.jobject, w, h C.jfloat, full C.jboolean) C.jstring {
	payload := android.Render(&session, html, float64(w), float64(h), false, full != 0)
	cs := C.CString(payload)
	defer C.free(unsafe.Pointer(cs))
	return C.frame(env, cs)
}
