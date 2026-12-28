package dev.tailnative;

import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.ClipDrawable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.LayerDrawable;
import android.graphics.drawable.RippleDrawable;
import android.text.Editable;
import android.text.InputType;
import android.text.TextUtils;
import android.text.TextWatcher;
import android.util.DisplayMetrics;
import android.util.LruCache;
import android.util.SparseArray;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.inputmethod.EditorInfo;
import android.widget.AdapterView;
import android.widget.ArrayAdapter;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.Spinner;
import android.widget.Switch;
import android.widget.TextView;
import org.json.JSONArray;
import org.json.JSONObject;
import java.util.ArrayList;
import java.util.List;

/**
 * Reusable zero-WebView, zero-AndroidX native View renderer for TailNative JSON trees.
 */
public class TailNativeView extends FrameLayout {
    public interface Bridge {
        String render(float widthDp, float heightDp, boolean dark);
        String event(String name, String value, boolean checked, float widthDp, float heightDp, boolean dark);
    }

    public interface ThemeListener {
        void onRootBackgroundChanged(int bgColor, boolean dark);
    }

    private final Bridge bridge;
    private ThemeListener themeListener;
    private final float density;
    private float widthDp = 411f;
    private float heightDp = 800f;
    private int topInsetPx = 0;
    private int botInsetPx = 0;
    private boolean dark = false;
    private boolean suppressEvents = false;
    private int nodeSeq = 0;
    private final LruCache<String, Bitmap> bitmapCache = new LruCache<>(16);

    public TailNativeView(Context context, Bridge bridge) {
        super(context);
        this.bridge = bridge;
        DisplayMetrics dm = context.getResources().getDisplayMetrics();
        this.density = dm.density;
    }

    public void setThemeListener(ThemeListener listener) {
        this.themeListener = listener;
    }

    public boolean setInsets(int topPx, int bottomPx) {
        if (this.topInsetPx == topPx && this.botInsetPx == bottomPx) {
            return false;
        }
        this.topInsetPx = topPx;
        this.botInsetPx = bottomPx;
        return true;
    }

    public void setDark(boolean dark) {
        this.dark = dark;
    }

    public void render() {
        DisplayMetrics dm = getResources().getDisplayMetrics();
        int wPx = getWidth() > 0 ? getWidth() : dm.widthPixels;
        int hPx = getHeight() > 0 ? getHeight() : dm.heightPixels;
        int usableH = Math.max(100, hPx - topInsetPx - botInsetPx);
        widthDp = wPx / density;
        heightDp = usableH / density;
        String json = bridge.render(widthDp, heightDp, dark);
        applyTree(json);
    }

    private void dispatchEvent(String name, String value, boolean checked) {
        if (suppressEvents || name == null || name.isEmpty()) {
            return;
        }
        String json = bridge.event(name, value == null ? "" : value, checked, widthDp, heightDp, dark);
        if (json != null && !json.isEmpty()) {
            applyTree(json);
        }
    }

    private int dp(double v) {
        return (int) Math.round(v * density);
    }

    private void applyTree(String json) {
        try {
            // Preserve focused EditText identity & cursor across re-renders.
            int focusTag = -1;
            int selStart = -1;
            int selEnd = -1;
            View curFocus = findFocus();
            if (curFocus instanceof EditText && curFocus.getTag() instanceof Integer) {
                focusTag = (Integer) curFocus.getTag();
                EditText fet = (EditText) curFocus;
                selStart = fet.getSelectionStart();
                selEnd = fet.getSelectionEnd();
            }

            JSONObject obj = new JSONObject(json);
            suppressEvents = true;
            nodeSeq = 0;
            removeAllViews();

            int rootBg = obj.optInt("bg", dark ? 0xFF0F172A : 0xFFF8FAFC);
            setBackgroundColor(rootBg);
            if (themeListener != null) {
                themeListener.onRootBackgroundChanged(rootBg, dark);
            }

            View tree = buildView(obj);
            FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                Math.max(1, dp(obj.optDouble("h", heightDp)))
            );
            lp.topMargin = topInsetPx;
            addView(tree, lp);

            if (focusTag >= 0) {
                View restored = findViewWithTag(focusTag);
                if (restored instanceof EditText) {
                    restored.requestFocus();
                    EditText ret = (EditText) restored;
                    int len = ret.getText().length();
                    if (selStart >= 0 && selEnd >= 0) {
                        ret.setSelection(Math.min(selStart, len), Math.min(selEnd, len));
                    }
                }
            }
        } catch (Exception e) {
            TextView tv = new TextView(getContext());
            tv.setText("Render error: " + e.getMessage());
            tv.setTextColor(Color.RED);
            tv.setPadding(32, 96, 32, 32);
            removeAllViews();
            addView(tv);
        } finally {
            post(() -> suppressEvents = false);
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
            int strokeColor = bd != 0 ? bd : (dark ? 0xFF334155 : 0xFFE2E8F0);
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

    private static List<String> splitOptions(String raw) {
        List<String> out = new ArrayList<>();
        if (raw == null || raw.isEmpty()) {
            return out;
        }
        String sep = raw.contains("\n") ? "\n" : "\\|";
        for (String s : raw.split(sep)) {
            String t = s.trim();
            if (!t.isEmpty()) {
                out.add(t);
            }
        }
        return out;
    }

    private Drawable makeProgressDrawable(JSONObject n) {
        double h = n.optDouble("h", 8);
        float radius = (float) ((h / 2.0) * density);
        int trackColor = n.optInt("bg", dark ? 0xFF334155 : 0xFFE2E8F0);
        int fillColor = n.optInt("c", 0xFF2563EB);

        GradientDrawable track = new GradientDrawable();
        track.setColor(trackColor);
        track.setCornerRadius(radius);

        GradientDrawable fill = new GradientDrawable();
        fill.setColor(fillColor);
        fill.setCornerRadius(radius);

        LayerDrawable ld = new LayerDrawable(new Drawable[]{
            track,
            new ClipDrawable(fill, Gravity.START, ClipDrawable.HORIZONTAL)
        });
        ld.setId(0, android.R.id.background);
        ld.setId(1, android.R.id.progress);
        return ld;
    }

    private Drawable makeButtonBg(JSONObject n, int fallbackBg, boolean disabled) {
        GradientDrawable base = makeBg(n, fallbackBg);
        if (disabled) {
            return base;
        }
        int bg = n.optInt("bg", fallbackBg);
        boolean lightBg = Color.luminance(bg) > 0.5f;
        int ripple = lightBg ? 0x22000000 : 0x33FFFFFF;
        GradientDrawable mask = makeBg(n, 0xFFFFFFFF);
        return new RippleDrawable(ColorStateList.valueOf(ripple), base, mask);
    }

    private Bitmap getCachedBitmap(String path) {
        if (path == null || path.isEmpty() || path.startsWith("sf:")) {
            return null;
        }
        Bitmap cached = bitmapCache.get(path);
        if (cached != null) {
            return cached;
        }
        Bitmap bm = BitmapFactory.decodeFile(path);
        if (bm != null) {
            bitmapCache.put(path, bm);
        }
        return bm;
    }

    private void syncVirtualChildren(FrameLayout box, JSONArray ch, int scrollY, int viewH, SparseArray<View> mounted) {
        int overscan = dp(160);
        int topBound = scrollY - overscan;
        int botBound = scrollY + viewH + overscan;
        for (int i = 0; i < ch.length(); i++) {
            JSONObject c = ch.optJSONObject(i);
            if (c == null) continue;
            int cy = dp(c.optDouble("y", 0));
            int chPx = Math.max(1, dp(c.optDouble("h", 0)));
            boolean visible = (cy + chPx) >= topBound && cy <= botBound;
            View cur = mounted.get(i);
            if (visible && cur == null) {
                View child = buildView(c);
                FrameLayout.LayoutParams clp = new FrameLayout.LayoutParams(
                    Math.max(1, dp(c.optDouble("w", 0))),
                    chPx
                );
                clp.leftMargin = dp(c.optDouble("x", 0));
                clp.topMargin = cy;
                box.addView(child, clp);
                mounted.put(i, child);
            } else if (!visible && cur != null) {
                box.removeView(cur);
                mounted.remove(i);
            }
        }
    }

    private View buildView(JSONObject n) {
        Context ctx = getContext();
        String tag = n.optString("t", "div");
        JSONObject ev = n.optJSONObject("ev");
        boolean disabled = n.optBoolean("dis", false);
        int viewIdTag = nodeSeq++;
        View v;

        switch (tag) {
            case "h1":
            case "h2":
            case "h3":
            case "p":
            case "span":
            case "label": {
                TextView tv = new TextView(ctx);
                tv.setText(n.optString("tx", ""));
                tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 13));
                tv.setTypeface(makeTypeface(n));
                tv.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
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
                    } else if (n.optBoolean("wr", false)) {
                        tv.setSingleLine(false);
                    }
                }
                v = tv;
                break;
            }
            case "button": {
                Button btn = new Button(ctx);
                btn.setAllCaps(false);
                btn.setText(n.optString("tx", ""));
                btn.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 13));
                btn.setTypeface(makeTypeface(n));
                btn.setTextColor(n.optInt("c", 0xFFFFFFFF));
                btn.setBackground(makeButtonBg(n, 0xFF2563EB, disabled));
                btn.setEnabled(!disabled);
                btn.setPadding(0, 0, 0, 0);
                btn.setStateListAnimator(null);
                final String clickEv = ev != null ? ev.optString("click", "") : "";
                final String btnVal = n.optString("v", "");
                if (!clickEv.isEmpty()) {
                    btn.setOnClickListener(x -> dispatchEvent(clickEv, btnVal, false));
                }
                v = btn;
                break;
            }
            case "input": {
                EditText et = new EditText(ctx);
                et.setSingleLine(true);
                et.setText(n.optString("v", ""));
                et.setHint(n.optString("ph", ""));
                et.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 14));
                et.setTypeface(makeTypeface(n));
                et.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                et.setHintTextColor(dark ? 0xFF64748B : 0xFF94A3B8);
                et.setBackground(makeBg(n, dark ? 0xFF1E293B : 0xFFFFFFFF));
                et.setPadding(dp(12), dp(6), dp(12), dp(6));
                et.setEnabled(!disabled);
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
                            dispatchEvent(chEv, s.toString(), false);
                        }
                    });
                }
                if (!subEv.isEmpty()) {
                    et.setOnEditorActionListener((tv, actionId, event) -> {
                        dispatchEvent(subEv, tv.getText().toString(), false);
                        return true;
                    });
                }
                v = et;
                break;
            }
            case "textarea": {
                EditText et = new EditText(ctx);
                et.setSingleLine(false);
                et.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_MULTI_LINE);
                et.setGravity(Gravity.TOP | Gravity.START);
                et.setVerticalScrollBarEnabled(true);
                et.setText(n.optString("v", ""));
                et.setHint(n.optString("ph", ""));
                et.setTextSize(TypedValue.COMPLEX_UNIT_SP, (float) n.optDouble("fs", 13));
                et.setTypeface(makeTypeface(n));
                et.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                et.setHintTextColor(dark ? 0xFF64748B : 0xFF94A3B8);
                et.setBackground(makeBg(n, dark ? 0xFF0F172A : 0xFFFFFFFF));
                et.setPadding(dp(10), dp(8), dp(10), dp(8));
                et.setEnabled(!disabled);
                final String chEv = ev != null ? ev.optString("change", "") : "";
                if (!chEv.isEmpty()) {
                    et.addTextChangedListener(new TextWatcher() {
                        @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
                        @Override public void onTextChanged(CharSequence s, int start, int before, int count) {}
                        @Override public void afterTextChanged(Editable s) {
                            dispatchEvent(chEv, s.toString(), false);
                        }
                    });
                }
                v = et;
                break;
            }
            case "select": {
                Spinner sp = new Spinner(ctx);
                List<String> opts = splitOptions(n.optString("op", ""));
                final int fg = n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A);
                final float fs = (float) n.optDouble("fs", 13);
                ArrayAdapter<String> adapter = new ArrayAdapter<String>(ctx, android.R.layout.simple_spinner_item, opts) {
                    @Override
                    public View getView(int pos, View conv, ViewGroup parent) {
                        TextView tv = (TextView) super.getView(pos, conv, parent);
                        tv.setTextColor(fg);
                        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, fs);
                        return tv;
                    }
                    @Override
                    public View getDropDownView(int pos, View conv, ViewGroup parent) {
                        TextView tv = (TextView) super.getDropDownView(pos, conv, parent);
                        tv.setTextColor(dark ? 0xFFF1F5F9 : 0xFF0F172A);
                        tv.setBackgroundColor(dark ? 0xFF1E293B : 0xFFFFFFFF);
                        tv.setPadding(dp(12), dp(10), dp(12), dp(10));
                        return tv;
                    }
                };
                adapter.setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item);
                sp.setAdapter(adapter);
                sp.setBackground(makeBg(n, dark ? 0xFF1E293B : 0xFFFFFFFF));
                sp.setPadding(dp(8), 0, dp(8), 0);
                sp.setEnabled(!disabled);
                String curVal = n.optString("v", "");
                int selIdx = opts.indexOf(curVal);
                if (selIdx >= 0) {
                    sp.setSelection(selIdx, false);
                }
                final String chEv = ev != null ? ev.optString("change", "") : "";
                if (!chEv.isEmpty()) {
                    final boolean[] ready = {false};
                    sp.setOnItemSelectedListener(new AdapterView.OnItemSelectedListener() {
                        @Override
                        public void onItemSelected(AdapterView<?> parent, View view, int pos, long id) {
                            if (!ready[0]) {
                                ready[0] = true;
                                return;
                            }
                            if (pos >= 0 && pos < opts.size()) {
                                dispatchEvent(chEv, opts.get(pos), false);
                            }
                        }
                        @Override public void onNothingSelected(AdapterView<?> parent) {}
                    });
                }
                v = sp;
                break;
            }
            case "toggle": {
                Switch sw = new Switch(ctx);
                sw.setChecked(n.optBoolean("ck", false));
                sw.setEnabled(!disabled);
                int[][] states = new int[][]{
                    new int[]{android.R.attr.state_checked},
                    new int[]{-android.R.attr.state_checked}
                };
                sw.setThumbTintList(new ColorStateList(states, new int[]{0xFFFFFFFF, dark ? 0xFFCBD5E1 : 0xFFF8FAFC}));
                sw.setTrackTintList(new ColorStateList(states, new int[]{0xFF2563EB, dark ? 0xFF475569 : 0xFFCBD5E1}));
                final String togEv = ev != null ? ev.optString("toggle", ev.optString("change", "")) : "";
                if (!togEv.isEmpty()) {
                    sw.setOnCheckedChangeListener((b, chk) -> dispatchEvent(togEv, "", chk));
                }
                v = sw;
                break;
            }
            case "checkbox": {
                CheckBox cb = new CheckBox(ctx);
                cb.setText(n.optString("tx", ""));
                cb.setChecked(n.optBoolean("ck", false));
                cb.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                cb.setEnabled(!disabled);
                final String togEv = ev != null ? ev.optString("toggle", ev.optString("change", "")) : "";
                if (!togEv.isEmpty()) {
                    cb.setOnCheckedChangeListener((b, chk) -> dispatchEvent(togEv, "", chk));
                }
                v = cb;
                break;
            }
            case "progress": {
                ProgressBar pb = new ProgressBar(ctx, null, android.R.attr.progressBarStyleHorizontal);
                pb.setMax(100);
                pb.setProgressDrawable(makeProgressDrawable(n));
                pb.setProgress((int) Math.max(0, Math.min(100, n.optDouble("pr", 0))));
                v = pb;
                break;
            }
            case "img": {
                ImageView iv = new ImageView(ctx);
                iv.setScaleType(ImageView.ScaleType.FIT_CENTER);
                Bitmap bm = getCachedBitmap(n.optString("src", ""));
                if (bm != null) {
                    iv.setImageBitmap(bm);
                }
                v = iv;
                break;
            }
            default: {
                boolean scrollY = n.optBoolean("sy", false);
                FrameLayout box = new FrameLayout(ctx);
                JSONArray ch = n.optJSONArray("ch");
                double viewHVal = n.optDouble("h", 0);
                double maxChildEnd = 0;
                double padBottom = n.optDouble("pb", 0);
                if (ch != null) {
                    for (int i = 0; i < ch.length(); i++) {
                        JSONObject c = ch.optJSONObject(i);
                        if (c == null) continue;
                        double end = c.optDouble("y", 0) + c.optDouble("h", 0);
                        if (end > maxChildEnd) maxChildEnd = end;
                    }
                }
                double docH = Math.max(viewHVal, maxChildEnd + padBottom);
                if (scrollY && ch != null && ch.length() > 24) {
                    ScrollView sv = new ScrollView(ctx);
                    sv.setBackground(makeBg(n, Color.TRANSPARENT));
                    int viewH = Math.max(1, dp(n.optDouble("h", 0)));
                    sv.addView(box, new FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        Math.max(viewH, dp(docH))
                    ));
                    SparseArray<View> mounted = new SparseArray<>();
                    syncVirtualChildren(box, ch, 0, viewH, mounted);
                    sv.setOnScrollChangeListener((view, scrollX, curY, oldX, oldY) ->
                        syncVirtualChildren(box, ch, curY, viewH, mounted));
                    v = sv;
                } else {
                    if (ch != null) {
                        for (int i = 0; i < ch.length(); i++) {
                            JSONObject c = ch.optJSONObject(i);
                            if (c == null) continue;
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
                        ScrollView sv = new ScrollView(ctx);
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
                }
                break;
            }
        }

        if (!"button".equals(tag) && ev != null) {
            final String clickEv = ev.optString("click", "");
            if (!clickEv.isEmpty() && !disabled) {
                final String val = n.optString("v", "");
                v.setClickable(true);
                v.setOnClickListener(x -> dispatchEvent(clickEv, val, false));
            }
        }
        v.setTag(viewIdTag);
        if (n.optBoolean("hop", false)) {
            v.setAlpha((float) n.optDouble("opac", 1.0));
        } else if (disabled && !"button".equals(tag)) {
            v.setAlpha(0.55f);
        }
        return v;
    }
}
