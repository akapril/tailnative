//go:build android && cgo

package android

/*
#include <jni.h>
#include <stdint.h>

typedef struct {
    JavaVM *vm;
    jclass cls;
    jobject metrics;
    // ART may encode method IDs as small integers. Keep them out of Go's
    // pointer map even though jni.h declares jmethodID as a pointer.
    uintptr_t measure;
} text_bridge;

static text_bridge configure_text(JNIEnv *env, jclass cls, jobject metrics, text_bridge old) {
    if (old.cls) (*env)->DeleteGlobalRef(env, old.cls);
    if (old.metrics) (*env)->DeleteGlobalRef(env, old.metrics);
    text_bridge b = {0};
    if (!metrics || (*env)->GetJavaVM(env, &b.vm) != JNI_OK) return b;
    b.measure = (uintptr_t)(*env)->GetStaticMethodID(env, cls, "measureText",
        "(Landroid/util/DisplayMetrics;Ljava/lang/String;FIZF)[F");
    if (b.measure) b.cls = (*env)->NewGlobalRef(env, cls);
    if (b.cls) b.metrics = (*env)->NewGlobalRef(env, metrics);
    if (!b.metrics) {
        if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
        if (b.cls) (*env)->DeleteGlobalRef(env, b.cls);
        return (text_bridge){0};
    }
    return b;
}

typedef struct { jfloat w, h; } text_bounds;

// Keep the thread-local JNIEnv inside this one cgo call. Go callers may
// run on workers as well as the Activity's already attached UI thread.
static text_bounds measure_text(text_bridge b, jchar *units, jsize n,
        jfloat size, jint weight, jboolean mono, jfloat width) {
    text_bounds result = {0};
    if (!b.metrics) return result;
    JNIEnv *env;
    jint status = (*b.vm)->GetEnv(b.vm, (void**)&env, JNI_VERSION_1_6);
    if (status == JNI_EDETACHED) {
        if ((*b.vm)->AttachCurrentThread(b.vm, &env, NULL) != JNI_OK) return result;
    } else if (status != JNI_OK) {
        return result;
    }

    jstring str = (*env)->NewString(env, units, n);
    if (str) {
        jfloatArray bounds = (*env)->CallStaticObjectMethod(env, b.cls, (jmethodID)b.measure,
            b.metrics, str, size, weight, mono, width);
        if (!(*env)->ExceptionCheck(env) && bounds) {
            jfloat values[2];
            if ((*env)->GetArrayLength(env, bounds) == 2) {
                (*env)->GetFloatArrayRegion(env, bounds, 0, 2, values);
                if (!(*env)->ExceptionCheck(env)) result = (text_bounds){values[0], values[1]};
            }
            (*env)->DeleteLocalRef(env, bounds);
        }
        (*env)->DeleteLocalRef(env, str);
    }
    if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
    if (status == JNI_EDETACHED) (*b.vm)->DetachCurrentThread(b.vm);
    return result;
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/akapril/tailnative"
)

// Do not release global references until all in-flight JNI calls finish.
var textHost struct {
	sync.RWMutex
	bridge C.text_bridge
}

//export Java_dev_tailnative_TailNativeView_nativeSetTextMeasurer
func Java_dev_tailnative_TailNativeView_nativeSetTextMeasurer(env *C.JNIEnv, cls C.jclass, metrics C.jobject) {
	textHost.Lock()
	defer textHost.Unlock()
	textHost.bridge = C.configure_text(env, cls, metrics, textHost.bridge)
	if textHost.bridge.metrics == 0 {
		tailnative.SetTextMeasurer(nil)
		return
	}
	tailnative.SetTextMeasurer(staticLayout(measureNative))
}

func measureNative(text []uint16, size float32, weight int32, mono bool, maxWidth float32) (float32, float32) {
	var fixed C.jboolean
	if mono {
		fixed = 1
	}
	textHost.RLock()
	defer textHost.RUnlock()
	b := C.measure_text(textHost.bridge, (*C.jchar)(unsafe.Pointer(&text[0])), C.jsize(len(text)),
		C.jfloat(size), C.jint(weight), fixed, C.jfloat(maxWidth))
	return float32(b.w), float32(b.h)
}
