package dev.tailnative.hello;

import android.app.Activity;
import android.content.res.Configuration;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.text.Editable;
import android.text.InputType;
import android.text.TextUtils;
import android.text.TextWatcher;
import android.util.DisplayMetrics;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.inputmethod.EditorInfo;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.Switch;
import android.widget.TextView;
import org.json.JSONArray;
import org.json.JSONObject;

public class TailNativeActivity extends Activity {
    static {
        System.loadLibrary("tailnative");
    }

    private native String nativeRender(float widthDp, float heightDp, boolean dark);
    private native String nativeEvent(String name, String value, boolean checked, float widthDp, float heightDp, boolean dark);

    private FrameLayout root;
    private float density = 1f;
    private float widthDp = 411f;
    private float heightDp = 800f;
    private int topInsetPx = 0;
    private int botInsetPx = 0;
    private boolean dark = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        DisplayMetrics dm = getResources().getDisplayMetrics();
        density = dm.density;
        dark = isNightMode();

        root = new FrameLayout(this);
        root.setFitsSystemWindows(false);
        setContentView(root);

        root.setOnApplyWindowInsetsListener((v, insets) -> {
            if (android.os.Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets sys = insets.getInsets(WindowInsets.Type.systemBars());
                topInsetPx = sys.top;
                botInsetPx = sys.bottom;
            } else {
                topInsetPx = insets.getSystemWindowInsetTop();
                botInsetPx = insets.getSystemWindowInsetBottom();
            }
            measureAndRender();
            return insets;
        });

        root.post(this::measureAndRender);
    }

    @Override
    public void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        dark = isNightMode();
        measureAndRender();
    }

    private boolean isNightMode() {
        int mode = getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK;
        return mode == Configuration.UI_MODE_NIGHT_YES;
    }

    private void measureAndRender() {
        DisplayMetrics dm = getResources().getDisplayMetrics();
        int wPx = root.getWidth() > 0 ? root.getWidth() : dm.widthPixels;
        int hPx = root.getHeight() > 0 ? root.getHeight() : dm.heightPixels;
        int usableH = Math.max(100, hPx - topInsetPx - botInsetPx);
        widthDp = wPx / density;
        heightDp = usableH / density;
        String json = nativeRender(widthDp, heightDp, dark);
        applyTree(json);
    }

    private void sendEvent(String name, String value, boolean checked) {
        String json = nativeEvent(name, value == null ? "" : value, checked, widthDp, heightDp, dark);
        if (json != null && !json.isEmpty()) {
            applyTree(json);
        }
    }

    private int dp(double v) {
        return (int) Math.round(v * density);
    }

    private void applyTree(String json) {
        try {
            JSONObject obj = new JSONObject(json);
            root.removeAllViews();
            int rootBg = obj.optInt("bg", dark ? 0xFF0F172A : 0xFFF8FAFC);
            root.setBackgroundColor(rootBg);
            if (getWindow() != null) {
                getWindow().setStatusBarColor(rootBg);
                getWindow().setNavigationBarColor(rootBg);
                if (android.os.Build.VERSION.SDK_INT >= 30) {
                    android.view.WindowInsetsController ctrl = getWindow().getInsetsController();
                    if (ctrl != null) {
                        int mask = android.view.WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                            | android.view.WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                        ctrl.setSystemBarsAppearance(dark ? 0 : mask, mask);
                    }
                }
            }
            View tree = buildView(obj);
            FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                Math.max(1, dp(obj.optDouble("h", heightDp)))
            );
            lp.topMargin = topInsetPx;
            root.addView(tree, lp);
        } catch (Exception e) {
            TextView tv = new TextView(this);
            tv.setText("Render error: " + e.getMessage());
            tv.setTextColor(Color.RED);
            tv.setPadding(32, 96, 32, 32);
            root.removeAllViews();
            root.addView(tv);
        }
    }

    private GradientDrawable makeBg(JSONObject n, int fallbackBg) {
        int bg = n.optInt("bg", fallbackBg);
        int bd = n.optInt("bd", 0);
        double bw = n.optDouble("bw", 0);
        double r = n.optDouble("r", 0);
        double h = n.optDouble("h", 0);
        if (r > 100 && h > 0) {
            r = h / 2.0;
        }
        GradientDrawable gd = new GradientDrawable();
        gd.setColor(bg);
        if (r > 0) {
            gd.setCornerRadius((float) (r * density));
        }
        if (bw > 0) {
            int strokeColor = bd != 0 ? bd : 0xFFE2E8F0;
            gd.setStroke(Math.max(1, dp(bw)), strokeColor);
        }
        return gd;
    }

    private Typeface makeTypeface(JSONObject n) {
        boolean mono = n.optBoolean("mo", false);
        int weight = n.optInt("fw", 400);
        int style = weight >= 600 ? Typeface.BOLD : Typeface.NORMAL;
        return Typeface.create(mono ? Typeface.MONOSPACE : Typeface.SANS_SERIF, style);
    }

    private View buildView(JSONObject n) {
        String tag = n.optString("t", "div");
        JSONObject ev = n.optJSONObject("ev");
        boolean disabled = n.optBoolean("dis", false);
        View v;

        switch (tag) {
            case "h1":
            case "h2":
            case "h3":
            case "p":
            case "span":
            case "label": {
                TextView tv = new TextView(this);
                tv.setText(n.optString("tx", ""));
                float fs = (float) n.optDouble("fs", 13);
                tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, fs);
                tv.setTypeface(makeTypeface(n));
                int fg = n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A);
                tv.setTextColor(fg);
                boolean isBadge = n.optInt("bg", 0) != 0 || n.optDouble("r", 0) > 0 || n.optDouble("bw", 0) > 0;
                if (isBadge) {
                    tv.setBackground(makeBg(n, Color.TRANSPARENT));
                    tv.setGravity(Gravity.CENTER);
                    tv.setSingleLine(true);
                } else {
                    int al = n.optInt("al", 0);
                    tv.setGravity((al == 1 ? Gravity.CENTER_HORIZONTAL : al == 2 ? Gravity.END : Gravity.START) | Gravity.CENTER_VERTICAL);
                    if (n.optBoolean("tr", false)) {
                        tv.setSingleLine(true);
                        tv.setEllipsize(TextUtils.TruncateAt.END);
                    }
                }
                v = tv;
                break;
            }
            case "button": {
                Button btn = new Button(this);
                btn.setAllCaps(false);
                btn.setText(n.optString("tx", ""));
                btn.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 13));
                btn.setTypeface(makeTypeface(n));
                btn.setTextColor(n.optInt("c", 0xFFFFFFFF));
                btn.setBackground(makeBg(n, 0xFF2563EB));
                btn.setEnabled(!disabled);
                btn.setPadding(0, 0, 0, 0);
                final String clickEv = ev != null ? ev.optString("click", "") : "";
                final String btnVal = n.optString("v", "");
                if (!clickEv.isEmpty()) {
                    btn.setOnClickListener(x -> sendEvent(clickEv, btnVal, false));
                }
                v = btn;
                break;
            }
            case "input": {
                EditText et = new EditText(this);
                et.setSingleLine(true);
                et.setText(n.optString("v", ""));
                et.setHint(n.optString("ph", ""));
                et.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 14));
                et.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                et.setHintTextColor(dark ? 0xFF64748B : 0xFF94A3B8);
                et.setBackground(makeBg(n, dark ? 0xFF1E293B : 0xFFFFFFFF));
                et.setPadding(dp(12), dp(6), dp(12), dp(6));
                if ("password".equals(n.optString("ty", ""))) {
                    et.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
                }
                et.setImeOptions(EditorInfo.IME_ACTION_DONE);
                final String chEv = ev != null ? ev.optString("change", "") : "";
                final String subEv = ev != null ? ev.optString("submit", "") : "";
                if (!chEv.isEmpty()) {
                    et.addTextChangedListener(new TextWatcher() {
                        @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
                        @Override public void onTextChanged(CharSequence s, int start, int before, int count) {}
                        @Override public void afterTextChanged(Editable s) {
                            sendEvent(chEv, s.toString(), false);
                        }
                    });
                }
                if (!subEv.isEmpty()) {
                    et.setOnEditorActionListener((tv, actionId, event) -> {
                        sendEvent(subEv, tv.getText().toString(), false);
                        return true;
                    });
                }
                v = et;
                break;
            }
            case "toggle": {
                Switch sw = new Switch(this);
                sw.setChecked(n.optBoolean("ck", false));
                sw.setEnabled(!disabled);
                final String togEv = ev != null ? ev.optString("toggle", ev.optString("change", "")) : "";
                if (!togEv.isEmpty()) {
                    sw.setOnCheckedChangeListener((b, chk) -> sendEvent(togEv, "", chk));
                }
                v = sw;
                break;
            }
            case "checkbox": {
                CheckBox cb = new CheckBox(this);
                cb.setText(n.optString("tx", ""));
                cb.setChecked(n.optBoolean("ck", false));
                cb.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                cb.setEnabled(!disabled);
                final String togEv = ev != null ? ev.optString("toggle", ev.optString("change", "")) : "";
                if (!togEv.isEmpty()) {
                    cb.setOnCheckedChangeListener((b, chk) -> sendEvent(togEv, "", chk));
                }
                v = cb;
                break;
            }
            case "progress": {
                ProgressBar pb = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
                pb.setMax(100);
                pb.setProgress((int) Math.max(0, Math.min(100, n.optDouble("pr", 0))));
                v = pb;
                break;
            }
            default: {
                boolean scrollY = n.optBoolean("sy", false);
                FrameLayout box = new FrameLayout(this);
                JSONArray ch = n.optJSONArray("ch");
                double docH = n.optDouble("h", 0);
                if (ch != null) {
                    for (int i = 0; i < ch.length(); i++) {
                        JSONObject c = ch.optJSONObject(i);
                        if (c == null) continue;
                        double end = c.optDouble("y", 0) + c.optDouble("h", 0);
                        if (end > docH) docH = end;
                        View child = buildView(c);
                        FrameLayout.LayoutParams clp = new FrameLayout.LayoutParams(
                            Math.max(1, dp(c.optDouble("w", 0))),
                            Math.max(1, dp(c.optDouble("h", 0)))
                        );
                        clp.leftMargin = dp(c.optDouble("x", 0));
                        clp.topMargin = dp(c.optDouble("y", 0));
                        box.addView(child, clp);
                    }
                }
                if (scrollY) {
                    ScrollView sv = new ScrollView(this);
                    sv.setBackground(makeBg(n, Color.TRANSPARENT));
                    sv.addView(box, new FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        Math.max(dp(n.optDouble("h", 0)), dp(docH))
                    ));
                    v = sv;
                } else {
                    if (n.optInt("bg", 0) != 0 || n.optDouble("r", 0) > 0 || n.optDouble("bw", 0) > 0) {
                        box.setBackground(makeBg(n, Color.TRANSPARENT));
                    }
                    v = box;
                }
                break;
            }
        }

        if (n.optBoolean("hop", false)) {
            v.setAlpha((float) n.optDouble("opac", 1.0));
        }
        return v;
    }
}
