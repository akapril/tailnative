package dev.tailnative.notes;

import android.app.Activity;
import android.content.res.Configuration;
import android.os.Build;
import android.os.Bundle;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import dev.tailnative.TailNativeView;

public class TailNativeActivity extends Activity {
    static {
        System.loadLibrary("tailnative");
    }

    private native void nativeInit(String filesDir);
    private native String nativeRender(float widthDp, float heightDp, boolean dark);
    private native String nativeEvent(String name, String value, boolean checked, float widthDp, float heightDp, boolean dark);

    private TailNativeView view;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        nativeInit(getFilesDir().getAbsolutePath());
        view = new TailNativeView(this, new TailNativeView.Bridge() {
            @Override public String render(float w, float h, boolean d) { return nativeRender(w, h, d); }
            @Override public String event(String name, String val, boolean chk, float w, float h, boolean d) {
                return nativeEvent(name, val, chk, w, h, d);
            }
        });
        view.setDark(isNightMode());
        view.setThemeListener((bg, isDark) -> {
            if (getWindow() != null) {
                getWindow().setStatusBarColor(bg);
                getWindow().setNavigationBarColor(bg);
                if (Build.VERSION.SDK_INT >= 30) {
                    WindowInsetsController ctrl = getWindow().getInsetsController();
                    if (ctrl != null) {
                        int mask = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                            | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                        ctrl.setSystemBarsAppearance(isDark ? 0 : mask, mask);
                    }
                }
            }
        });
        view.setOnApplyWindowInsetsListener((v, insets) -> {
            boolean changed;
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets sys = insets.getInsets(WindowInsets.Type.systemBars());
                changed = view.setInsets(sys.top, sys.bottom);
            } else {
                changed = view.setInsets(insets.getSystemWindowInsetTop(), insets.getSystemWindowInsetBottom());
            }
            if (changed) {
                view.render();
            }
            return insets;
        });
        setContentView(view);
        view.post(view::render);
    }

    @Override
    public void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        view.setDark(isNightMode());
        view.render();
    }

    private boolean isNightMode() {
        return (getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
            == Configuration.UI_MODE_NIGHT_YES;
    }
}
