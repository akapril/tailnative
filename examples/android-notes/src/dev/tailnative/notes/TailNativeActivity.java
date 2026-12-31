package dev.tailnative.notes;

import dev.tailnative.TailNativeView;

public class TailNativeActivity extends TailNativeView.HostActivity {
    static {
        System.loadLibrary("tailnative");
    }

    private native void nativeInit(String filesDir);
    private native String nativeRender(float widthDp, float heightDp, boolean dark);
    private native String nativeEvent(String name, String value, boolean checked, float widthDp, float heightDp, boolean dark);

    @Override
    protected TailNativeView.Bridge createBridge() {
        nativeInit(getFilesDir().getAbsolutePath());
        return new TailNativeView.Bridge() {
            @Override
            public String render(float w, float h, boolean d) {
                return nativeRender(w, h, d);
            }
            @Override
            public String resize(float w, float h, boolean d) {
                // No action, just diff the current state with the new viewport.
                return nativeEvent("", "", false, w, h, d);
            }
            @Override
            public String event(String name, String val, boolean chk, float w, float h, boolean d) {
                return nativeEvent(name, val, chk, w, h, d);
            }
        };
    }
}
