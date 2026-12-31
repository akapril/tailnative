//go:build android && cgo

package main

// #include <jni.h>
import "C"

import (
	"strconv"
	"time"

	tn "github.com/akapril/tailnative"
	_ "github.com/akapril/tailnative/mobile/android"
)

func main() {}

//export Java_dev_tailnative_measurecheck_TailNativeActivity_check
func Java_dev_tailnative_measurecheck_TailNativeActivity_check(env *C.JNIEnv, self C.jobject, width, height, wrapped C.jfloat) C.jboolean {
	// Exercise JNI attachment on a Go worker as well as layout on the UI thread.
	result := make(chan tn.TextMetrics)
	go func() { result <- tn.MeasureText("中文\x00🙂 TailNative", 16, 700, true, 0) }()
	got := <-result
	if C.jfloat(got.Width) != width || C.jfloat(got.Height) != height {
		return 0
	}
	root, err := tn.ParseHTML(`<div><p class="break-words text-base">中文换行测试 TailNative Android</p></div>`, false)
	if err != nil {
		return 0
	}
	tn.Layout(root, 100, 600)
	if C.jfloat(root.Children[0].H) != wrapped {
		return 0
	}
	return 1
}

//export Java_dev_tailnative_measurecheck_TailNativeActivity_bench
func Java_dev_tailnative_measurecheck_TailNativeActivity_bench(env *C.JNIEnv, self C.jobject, count C.jint, cached C.jboolean) C.jlong {
	labels := make([]string, int(count))
	for i := range labels {
		labels[i] = "TailNative 中文 " + strconv.Itoa(i)
	}
	if cached != 0 {
		tn.MeasureText(labels[0], 16, 400, false, 96)
	}
	start := time.Now()
	for _, label := range labels {
		if cached != 0 {
			label = labels[0]
		}
		tn.MeasureText(label, 16, 400, false, 96)
	}
	return C.jlong(time.Since(start).Nanoseconds() / int64(count))
}
