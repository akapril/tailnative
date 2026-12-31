package dev.tailnative.viewportcheck;

import android.content.res.Configuration;
import android.graphics.Insets;
import android.os.Bundle;
import android.util.Log;
import android.util.TypedValue;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.inputmethod.BaseInputConnection;
import android.widget.EditText;
import android.widget.TextView;
import dev.tailnative.TailNativeView;

// Exercise a real Session and the host's configuration/insets callbacks
// without changing system settings or depending on an installed keyboard.
public final class TailNativeActivity extends TailNativeView.HostActivity implements TailNativeView.Bridge {
    static { System.loadLibrary("tailnative"); }
    private native String frame(float w, float h, boolean full);
    private TailNativeView view;
    private ViewGroup root;
    private EditText editor;
    private float widthDp, heightDp;
    private int fullCount, resizeCount;
    private Configuration initial;

    protected TailNativeView.Bridge createBridge() { return this; }
    public String render(float w, float h, boolean dark) {
        fullCount++;
        return frame(widthDp = w, heightDp = h, true);
    }
    public String resize(float w, float h, boolean dark) {
        resizeCount++;
        return frame(widthDp = w, heightDp = h, false);
    }
    public String event(String name, String value, boolean checked, float w, float h, boolean dark) {
        throw new AssertionError("unexpected event " + name);
    }

    private static void check(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        initial = new Configuration(getResources().getConfiguration());
        ViewGroup content = findViewById(android.R.id.content);
        view = (TailNativeView) content.getChildAt(0);
        view.postDelayed(this::start, 350);
    }

    private void start() {
        root = (ViewGroup) view.getChildAt(0);
        editor = (EditText) root.getChildAt(1);
        editor.setShowSoftInputOnFocus(false);
        check(editor.requestFocus(), "initial focus");
        editor.setSelection(1, 2);
        BaseInputConnection.setComposingSpans(editor.getText());
        injectInsets(37, 11, 173);
        view.postDelayed(() -> {
            verify(37, 11, 173);
            int count = resizeCount;
            injectInsets(37, 11, 173);
            view.postDelayed(() -> {
                check(count == resizeCount, "duplicate insets");
                // Same safe size, different origin. Session returns an empty patch.
                injectInsets(11, 37, 173);
                view.postDelayed(() -> {
                    verify(11, 37, 173);
                    injectInsets(11, 37, 0);
                    view.postDelayed(this::resizeContent, 150);
                }, 150);
            }, 150);
        }, 150);
    }

    private void injectInsets(int left, int right, int ime) {
        view.dispatchApplyWindowInsets(new WindowInsets.Builder()
            .setInsets(WindowInsets.Type.statusBars(), Insets.of(0, 23, 0, 0))
            .setInsets(WindowInsets.Type.navigationBars(), Insets.of(0, 0, right, 41))
            .setInsets(WindowInsets.Type.displayCutout(), Insets.of(left, 17, 0, 0))
            .setInsets(WindowInsets.Type.ime(), Insets.of(0, 0, 0, ime)).build());
    }

    private void resizeContent() {
        verify(11, 37, 41);
        ViewGroup.LayoutParams params = view.getLayoutParams();
        params.width = view.getWidth() - 45;
        params.height = view.getHeight() - 71;
        view.setLayoutParams(params);
        view.postDelayed(() -> {
            verify(11, 37, 41);
            reconfigure(2f, initial.densityDpi, () -> {
                verifyScale(2f, initial.densityDpi);
                int dpi = initial.densityDpi == 320 ? 400 : 320;
                reconfigure(2f, dpi, () -> {
                    verifyScale(2f, dpi);
                    reconfigure(initial.fontScale, initial.densityDpi, () -> {
                        verifyScale(initial.fontScale, initial.densityDpi);
                        Log.i("ViewportCheck", "PASS insets cutout IME resize fontScale density selection composition");
                        finish();
                    });
                });
            });
        }, 150);
    }

    private void reconfigure(float scale, int dpi, Runnable after) {
        Configuration config = new Configuration(initial);
        config.fontScale = scale;
        config.densityDpi = dpi;
        // Isolated test APK only. Simulate the Resources update that precedes
        // a configuration callback without writing global font/display settings.
        getResources().updateConfiguration(config, null);
        onConfigurationChanged(config);
        view.postDelayed(after, 200);
    }

    private void verifyScale(float scale, int dpi) {
        Configuration config = getResources().getConfiguration();
        check(config.fontScale == scale && config.densityDpi == dpi, "test configuration");
        verify(11, 37, 41);
    }

    private void checkHeight(String name, TextView v, double expected, float density) {
        long px = Math.round(expected * density);
        check(v.getHeight() == px, name + " height expected " + px + "px (" + expected
            + "dp at " + density + "), got " + v.getHeight() + "px");
    }

    private void verify(int l, int r, int b) {
        float density = getResources().getDisplayMetrics().density;
        int w = view.getWidth() - l - r, h = view.getHeight() - 23 - b;
        check(Math.round(widthDp * density) == w && Math.round(heightDp * density) == h,
            "bridge " + widthDp + "x" + heightDp + " dp, expected " + w + "x" + h + " px at " + density);
        check(root.getLeft() == l && root.getTop() == 23 && root.getWidth() == w && root.getHeight() == h,
            "safe frame " + root);
        check(fullCount == 1 && root == view.getChildAt(0) && editor == root.getChildAt(1), "remount");
        check(editor.hasFocus() && editor.getSelectionStart() == 1 && editor.getSelectionEnd() == 2
            && BaseInputConnection.getComposingSpanStart(editor.getText()) == 0, "editor state");
        float px = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_SP, 20, getResources().getDisplayMetrics());
        TextView label = (TextView) root.getChildAt(0);
        TextView button = (TextView) root.getChildAt(3);
        check(label.getTextSize() == px && editor.getTextSize() == px && button.getTextSize() == px, "sp twice");
        // The bridge widens StaticLayout's float dp measurement to float64
        // before padding, then rounds once to pixels on the Java side.
        double line = TailNativeView.measureText(this, "Mg", 20, 400, false, 0)[1];
        checkHeight("label", label, line, density);
        checkHeight("editor", editor, Math.max(28, line + 12), density);
        checkHeight("button", button, Math.max(30, line + 6), density);
        check(root.getChildAt(2).getWidth() == Math.round(40 * density), "fixed dp frame");
    }
}
