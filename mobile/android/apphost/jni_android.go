//go:build android && cgo && !tailnative_web

package apphost

/*
#include <jni.h>
#include <stdint.h>

// One process-wide class reference. Never keep an Activity or a thread's
// JNIEnv in the Go runtime. ART method IDs may be small integers.
typedef struct {
    JavaVM *vm;
    jclass cls;
    uintptr_t post;
} ui_bridge;

static ui_bridge bind_ui(JNIEnv *env, jclass cls) {
    ui_bridge b = {0};
    if ((*env)->GetJavaVM(env, &b.vm) != JNI_OK) return b;
    b.post = (uintptr_t)(*env)->GetStaticMethodID(env, cls, "postToUI", "(Z)V");
    if (b.post) b.cls = (*env)->NewGlobalRef(env, cls);
    return b;
}

static void post_ui(ui_bridge b, jboolean quit) {
    JNIEnv *env;
    jint status = (*b.vm)->GetEnv(b.vm, (void**)&env, JNI_VERSION_1_6);
    if (status == JNI_EDETACHED) {
        if ((*b.vm)->AttachCurrentThread(b.vm, &env, NULL) != JNI_OK) return;
    } else if (status != JNI_OK) {
        return;
    }
    (*env)->CallStaticVoidMethod(env, b.cls, (jmethodID)b.post, quit);
    if (status == JNI_EDETACHED) {
        if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
        (*b.vm)->DetachCurrentThread(b.vm);
    }
}

static jsize byte_count(JNIEnv *env, jbyteArray src) {
    return src ? (*env)->GetArrayLength(env, src) : 0;
}

static void read_bytes(JNIEnv *env, jbyteArray src, jbyte *dst, jsize n) {
    (*env)->GetByteArrayRegion(env, src, 0, n, dst);
}

static jbyteArray frame_bytes(JNIEnv *env, const jbyte *src, jsize n) {
    jbyteArray out = (*env)->NewByteArray(env, n);
    if (out) (*env)->SetByteArrayRegion(env, out, 0, n, src);
    return out;
}
*/
import "C"

import (
	"sync/atomic"
	"unsafe"
)

var ui atomic.Pointer[C.ui_bridge]

//export Java_dev_tailnative_runtime_TailNativeActivity_nativeBind
func Java_dev_tailnative_runtime_TailNativeActivity_nativeBind(env *C.JNIEnv, cls C.jclass) {
	b := C.bind_ui(env, cls)
	if b.cls != 0 {
		ui.Store(&b)
	}
}

func wake() { postUI(0) }
func quit() { postUI(1) }

func postUI(quit C.jboolean) {
	if b := ui.Load(); b != nil {
		C.post_ui(*b, quit)
	}
}

func eventString(env *C.JNIEnv, src C.jbyteArray) string {
	n := C.byte_count(env, src)
	if n == 0 {
		return ""
	}
	b := make([]byte, int(n))
	C.read_bytes(env, src, (*C.jbyte)(unsafe.Pointer(&b[0])), n)
	return string(b)
}

//export Java_dev_tailnative_runtime_TailNativeActivity_nativeFrame
func Java_dev_tailnative_runtime_TailNativeActivity_nativeFrame(env *C.JNIEnv, _ C.jclass, name, value C.jbyteArray, checked C.jboolean, width, height C.jfloat, dark, full C.jboolean) C.jbyteArray {
	out := frame(eventString(env, name), eventString(env, value), checked != 0,
		float64(width), float64(height), dark != 0, full != 0)
	if len(out) == 0 {
		return 0
	}
	return C.frame_bytes(env, (*C.jbyte)(unsafe.Pointer(unsafe.StringData(out))), C.jsize(len(out)))
}
