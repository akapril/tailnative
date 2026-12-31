package dev.tailnative.runtime;

import android.os.Handler;
import android.os.Looper;
import dev.tailnative.TailNativeView;
import java.nio.charset.StandardCharsets;

/** Single-Activity host for a Go main package using App.Run. */
public final class TailNativeActivity extends TailNativeView.HostActivity implements TailNativeView.Bridge {
    private static final Handler UI = new Handler(Looper.getMainLooper());
    private static volatile TailNativeActivity current;
    private static boolean started;

    static {
        System.loadLibrary("tailnative");
    }

    private static native void nativeBind();
    private static native void nativeStart();
    private static native byte[] nativeFrame(byte[] name, byte[] value, boolean checked,
            float width, float height, boolean dark, boolean full);

    @Override
    protected TailNativeView.Bridge createBridge() {
        current = this;
        // Install lifecycle callbacks before HostActivity restores saved state.
        // A recreated Activity needs a fresh tree, but the Go app is process-wide.
        if (!started) {
            nativeBind();
            nativeStart();
            started = true;
        }
        return this;
    }

    @Override
    protected void onDestroy() {
        if (current == this) current = null;
        super.onDestroy();
    }

    // Called by Go from any thread. Always enqueue, even during an event on
    // the UI thread, so a render cannot reenter the current frame.
    private static void postToUI(boolean quit) {
        TailNativeActivity host = current;
        if (host == null) return;
        UI.post(() -> {
            if (host != current || host.isFinishing()) return;
            if (quit) host.finish();
            else host.requestRender();
        });
    }

    // Android strings and Go strings meet as UTF-8 byte arrays. JNI's
    // modified UTF-8 would corrupt embedded NULs and supplementary characters.
    private String frame(byte[] name, byte[] value, boolean checked,
            float w, float h, boolean dark, boolean full) {
        if (current != this || isFinishing()) return "";
        byte[] data = nativeFrame(name, value, checked, w, h, dark, full);
        return data == null ? "" : new String(data, StandardCharsets.UTF_8);
    }

    @Override
    public String render(float w, float h, boolean dark) {
        return frame(null, null, false, w, h, dark, true);
    }

    @Override
    public String resize(float w, float h, boolean dark) {
        return frame(null, null, false, w, h, dark, false);
    }

    @Override
    public String event(String name, String value, boolean checked, float w, float h, boolean dark) {
        return frame(name.getBytes(StandardCharsets.UTF_8), value.getBytes(StandardCharsets.UTF_8),
                checked, w, h, dark, false);
    }
}
