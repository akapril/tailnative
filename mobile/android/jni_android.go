//go:build android && cgo

package android

/*
#include <jni.h>

static jbyteArray make_state(JNIEnv *env, jbyte *src, jsize n) {
    jbyteArray out = (*env)->NewByteArray(env, n);
    if (out) (*env)->SetByteArrayRegion(env, out, 0, n, src);
    return out;
}
static jsize state_size(JNIEnv *env, jbyteArray in) {
    return in ? (*env)->GetArrayLength(env, in) : 0;
}
static void read_state(JNIEnv *env, jbyteArray in, jbyte *dst, jsize n) {
    (*env)->GetByteArrayRegion(env, in, 0, n, dst);
}
*/
import "C"
import "unsafe"

//export Java_dev_tailnative_TailNativeView_nativeLifecycle
func Java_dev_tailnative_TailNativeView_nativeLifecycle(env *C.JNIEnv, _ C.jclass, resumed, dark C.jboolean) {
	activity.update(resumed != 0, dark != 0)
}

// Use a byte[] for opaque Go strings. JNI modified UTF-8 would not preserve
// embedded NUL bytes or supplementary Unicode characters.

//export Java_dev_tailnative_TailNativeView_nativeSaveState
func Java_dev_tailnative_TailNativeView_nativeSaveState(env *C.JNIEnv, _ C.jclass) C.jbyteArray {
	b := []byte(activity.save())
	if len(b) == 0 {
		return 0
	}
	return C.make_state(env, (*C.jbyte)(unsafe.Pointer(&b[0])), C.jsize(len(b)))
}

//export Java_dev_tailnative_TailNativeView_nativeRestoreState
func Java_dev_tailnative_TailNativeView_nativeRestoreState(env *C.JNIEnv, _ C.jclass, state C.jbyteArray) {
	n := C.state_size(env, state)
	if n <= 0 || n > MaxStateBytes {
		return
	}
	b := make([]byte, int(n))
	C.read_state(env, state, (*C.jbyte)(unsafe.Pointer(&b[0])), n)
	activity.restore(string(b))
}
