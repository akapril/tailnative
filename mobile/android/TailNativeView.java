package dev.tailnative;

import android.app.Activity;
import android.content.Context;
import android.content.res.ColorStateList;
import android.content.res.Configuration;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Typeface;
import android.graphics.drawable.ClipDrawable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.LayerDrawable;
import android.graphics.drawable.RippleDrawable;
import android.os.Build;
import android.os.Bundle;
import android.text.Editable;
import android.text.InputType;
import android.text.Layout;
import android.text.StaticLayout;
import android.text.TextPaint;
import android.text.TextUtils;
import android.text.TextWatcher;
import android.util.DisplayMetrics;
import android.util.Log;
import android.util.LruCache;
import android.util.SparseArray;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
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
import org.json.JSONException;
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

    // These optional JNI methods are supplied by mobile/android. Existing
    // Bridge implementations can continue using TailNativeView on its own.
    private static native void nativeLifecycle(boolean resumed, boolean dark);
    private static native byte[] nativeSaveState();
    private static native void nativeRestoreState(byte[] data);

    /** Single-Activity shell for apps using android.BindLifecycle in Go. */
    public abstract static class HostActivity extends Activity {
        private static final String STATE_KEY = "dev.tailnative.instance";
        private TailNativeView view;
        private boolean resumed;

        protected abstract Bridge createBridge();

        @Override
        protected void onCreate(Bundle savedInstanceState) {
            super.onCreate(savedInstanceState);
            view = new TailNativeView(this, createBridge());
            view.setDark(isNightMode());
            if (savedInstanceState != null) {
                byte[] state = savedInstanceState.getByteArray(STATE_KEY);
                if (state != null) nativeRestoreState(state);
            }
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
        protected void onResume() {
            super.onResume();
            resumed = true;
            boolean dark = isNightMode();
            boolean changed = view.dark != dark;
            view.setDark(dark);
            nativeLifecycle(true, dark);
            if (changed) view.render();
        }

        @Override
        protected void onPause() {
            resumed = false;
            nativeLifecycle(false, view.dark);
            super.onPause();
        }

        @Override
        protected void onSaveInstanceState(Bundle outState) {
            super.onSaveInstanceState(outState);
            byte[] state = nativeSaveState();
            if (state != null) outState.putByteArray(STATE_KEY, state);
        }

        @Override
        public void onConfigurationChanged(Configuration newConfig) {
            super.onConfigurationChanged(newConfig);
            view.setDark(isNightMode());
            nativeLifecycle(resumed, view.dark);
            view.render();
        }

        private boolean isNightMode() {
            return (getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
                == Configuration.UI_MODE_NIGHT_YES;
        }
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
    private SplitDrag splitDrag;
    private DropGesture dropGesture;
    private boolean hasDropSources;
    private int nodeSeq = 0;
    private int rootNodeId = -1;
    private int lastPatchOps = 0;
    private final LruCache<String, Bitmap> bitmapCache = new LruCache<>(16);
    private final SparseArray<VirtualRows> virtualLists = new SparseArray<>();
    private final SparseArray<View> viewsById = new SparseArray<>();
    private final SparseArray<ViewGroup> containersById = new SparseArray<>();
    private final SparseArray<JSONObject> metaById = new SparseArray<>();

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

    public int getLastPatchOps() {
        return lastPatchOps;
    }

    /**
     * Native Android text measurement helper (StaticLayout) returning {widthDp, heightDp}.
     */
    public static float[] measureText(Context ctx, String text, float fontSizeSp, int weight, boolean mono, float maxWidthDp) {
        if (text == null || text.isEmpty()) {
            return new float[]{0f, fontSizeSp * 1.42f};
        }
        DisplayMetrics dm = ctx.getResources().getDisplayMetrics();
        TextPaint paint = new TextPaint(android.graphics.Paint.ANTI_ALIAS_FLAG);
        paint.setTextSize(TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_SP, fontSizeSp, dm));
        int style = weight >= 600 ? Typeface.BOLD : Typeface.NORMAL;
        paint.setTypeface(Typeface.create(mono ? Typeface.MONOSPACE : Typeface.SANS_SERIF, style));
        int widthPx = maxWidthDp > 0
            ? Math.max(1, Math.round(maxWidthDp * dm.density))
            : Math.max(1, (int) Math.ceil(paint.measureText(text)));
        StaticLayout sl = StaticLayout.Builder.obtain(text, 0, text.length(), paint, widthPx)
            .setAlignment(Layout.Alignment.ALIGN_NORMAL)
            .setIncludePad(false)
            .build();
        float maxLineW = 0f;
        for (int i = 0; i < sl.getLineCount(); i++) {
            float lw = sl.getLineWidth(i);
            if (lw > maxLineW) maxLineW = lw;
        }
        return new float[]{maxLineW / dm.density, Math.max(fontSizeSp * 1.2f, sl.getHeight() / dm.density)};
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
        sendEvent(name, value, checked);
    }

    // Direct pointer input can arrive while listener echoes from the last
    // patch are suppressed. Its release and cancellation must still arrive.
    private void sendEvent(String name, String value, boolean checked) {
        String json = bridge.event(name, value == null ? "" : value, checked, widthDp, heightDp, dark);
        if (json != null && !json.isEmpty()) {
            applyTree(json);
        }
    }

    private int dp(double v) {
        return (int) Math.round(v * density);
    }

    private void showInitialError() {
        if (getChildCount() != 0) return;
        TextView tv = new TextView(getContext());
        tv.setText("Unable to render this view.");
        tv.setTextColor(Color.RED);
        tv.setPadding(32, 96, 32, 32);
        addView(tv);
    }

    private void applyTree(String json) {
        if (json == null || json.isEmpty()) {
            showInitialError();
            return;
        }
        String trimmed = json.trim();
        if (trimmed.startsWith("[")) {
            applyPatch(trimmed);
            return;
        }
        try {
            // Preserve focused EditText identity & cursor across full re-renders.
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

            JSONObject obj = new JSONObject(trimmed);
            suppressEvents = true;
            nodeSeq = 0;
            hasDropSources = false;
            splitDrag = null;
            virtualLists.clear();
            viewsById.clear();
            containersById.clear();
            metaById.clear();
            removeAllViews();

            int rootBg = obj.optInt("bg", dark ? 0xFF0F172A : 0xFFF8FAFC);
            setBackgroundColor(rootBg);
            if (themeListener != null) {
                themeListener.onRootBackgroundChanged(rootBg, dark);
            }

            rootNodeId = obj.optInt("id", -1);
            View tree = buildView(obj);
            FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                Math.max(1, dp(obj.optDouble("h", heightDp)))
            );
            lp.topMargin = topInsetPx;
            addView(tree, lp);
            lastPatchOps = -1;
            Log.d("TailNative", "full mount id=" + rootNodeId + " views=" + viewsById.size());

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
            Log.e("TailNative", "Invalid render frame: " + e.getClass().getSimpleName());
            showInitialError();
        } finally {
            finishUpdate();
        }
    }

    private void applyPatch(String json) {
        try {
            JSONArray ops = new JSONArray(json);
            suppressEvents = true;
            for (int i = 0; i < ops.length(); i++) {
                JSONObject opObj = ops.optJSONObject(i);
                if (opObj == null) continue;
                String op = opObj.optString("op", "");
                int id = opObj.optInt("id", -1);
                int pid = opObj.optInt("pid", -1);
                int idx = Math.max(0, opObj.optInt("idx", 0));
                JSONObject n = opObj.optJSONObject("n");
                // Keep offscreen records current as well as the attached controls.
                // Only a row root needs deferred creation by the viewport.
                boolean defer = false;
                for (int j = 0; j < virtualLists.size(); j++) {
                    defer |= virtualLists.valueAt(j).apply(op, id, pid, idx, n);
                }
                if (defer) continue;
                switch (op) {
                    case "r": {
                        View v = viewsById.get(id);
                        if (v != null) {
                            unregisterSubtree(v);
                            if (v.getParent() instanceof ViewGroup) {
                                ((ViewGroup) v.getParent()).removeView(v);
                            }
                        }
                        break;
                    }
                    case "c": {
                        if (n == null) break;
                        ViewGroup parent = containersById.get(pid);
                        if (parent == null) {
                            View pv = viewsById.get(pid);
                            if (pv instanceof ViewGroup) {
                                parent = (ViewGroup) pv;
                            }
                        }
                        if (parent != null) {
                            View child = buildView(n);
                            FrameLayout.LayoutParams clp = new FrameLayout.LayoutParams(
                                Math.max(1, dp(n.optDouble("w", 0))),
                                Math.max(1, dp(n.optDouble("h", 0)))
                            );
                            clp.leftMargin = dp(n.optDouble("x", 0));
                            clp.topMargin = dp(n.optDouble("y", 0));
                            parent.addView(child, Math.min(idx, parent.getChildCount()), clp);
                        }
                        break;
                    }
                    case "u": {
                        View v = viewsById.get(id);
                        if (v != null && n != null) {
                            patchView(id, v, metaById.get(id), n);
                        }
                        break;
                    }
                    case "m": {
                        View v = viewsById.get(id);
                        ViewGroup parent = containersById.get(pid);
                        if (v != null && parent != null && v.getParent() == parent) {
                            moveChild(parent, v, idx);
                        }
                        break;
                    }
                }
            }
            if (virtualLists.size() != 0) refreshVirtualLists();
            lastPatchOps = ops.length();
            Log.d("TailNative", "patch ops=" + lastPatchOps);
        } catch (Exception e) {
            // A bridge can return the same broken patch from render().
            // Never recursively apply that response.
            Log.e("TailNative", "Invalid patch frame: " + e.getClass().getSimpleName());
            showInitialError();
        } finally {
            finishUpdate();
        }
    }

    private static void moveChild(ViewGroup parent, View child, int index) {
        int count = parent.getChildCount();
        index = Math.min(index, count - 1);
        if (parent.getChildAt(index) == child) return;
        if (index == count - 1) {
            child.bringToFront();
        } else if (!child.hasFocus()) {
            parent.removeView(child);
            parent.addView(child, index, child.getLayoutParams());
        } else {
            // Detaching a focused subtree would reset the IME and selection.
            // Rotate just the affected suffix in place, preserving its order.
            int from = parent.indexOfChild(child);
            int first = Math.min(index, from);
            List<View> suffix = new ArrayList<>(count - first);
            for (int i = first; i < count; i++) suffix.add(parent.getChildAt(i));
            suffix.add(index - first, suffix.remove(from - first));
            for (View v : suffix) v.bringToFront();
        }
    }

    private void refreshVirtualLists() {
        // Synchronizing the viewport can attach or detach nested lists.
        List<Integer> ids = new ArrayList<>();
        for (int i = 0; i < virtualLists.size(); i++) {
            VirtualRows rows = virtualLists.valueAt(i);
            if (rows.dirty) {
                ids.add(rows.owner);
                rows.dirty = false;
            }
        }
        for (int id : ids) {
            VirtualRows rows = virtualLists.get(id);
            if (rows == null) continue;
            ScrollContainer sv = (ScrollContainer) viewsById.get(id);
            FrameLayout box = (FrameLayout) containersById.get(id);
            JSONObject doc = metaById.get(id);
            int h = Math.max(1, dp(doc.optDouble("h", 0)));
            double bottom = 0;
            for (int i = 0; i < rows.children.length(); i++) {
                JSONObject child = rows.children.optJSONObject(i);
                if (child != null) bottom = Math.max(bottom, child.optDouble("y", 0) + child.optDouble("h", 0));
            }
            box.setMinimumHeight(Math.max(h, dp(bottom + doc.optDouble("pb", 0))));
            syncVirtualChildren(box, rows, sv.getScrollY(), h);
        }
    }

    private void finishUpdate() {
        post(() -> suppressEvents = false);
        // Remember a transient source replacement even if another patch
        // restores the same action before the user's next pointer event.
        DropGesture drag = dropGesture;
        if (drag != null && !drag.valid()) {
            drag.cancelled = true;
            post(() -> {
                if (dropGesture == drag) drag.cancel();
            });
        }
    }

    // A remove patch names only its root. Walk the mounted hierarchy, including
    // untagged ScrollView content wrappers, without scanning unrelated IDs.
    private void unregisterSubtree(View view) {
        if (splitDrag != null && splitDrag.handle == view) splitDrag = null;
        if (view instanceof ScrollContainer) {
            ((ScrollContainer) view).setHandlerName("");
            view.setOnScrollChangeListener(null);
        }
        if (view instanceof ViewGroup) {
            ViewGroup group = (ViewGroup) view;
            for (int i = 0; i < group.getChildCount(); i++) {
                unregisterSubtree(group.getChildAt(i));
            }
        }
        Object tag = view.getTag();
        // Legacy focus tags can overlap a stable ID. Only detach the owner.
        if (tag instanceof Integer && viewsById.get((Integer) tag) == view) {
            int id = (Integer) tag;
            virtualLists.remove(id);
            viewsById.remove(id);
            containersById.remove(id);
            metaById.remove(id);
        }
    }

    // Refresh handlers on every patch. Native controls such as CheckBox
    // own their own clicks unless a template explicitly binds one.
    private void bindActions(View v, JSONObject n, JSONObject old) {
        boolean button = "button".equals(n.optString("t"));
        boolean disabled = n.optBoolean("dis");
        JSONObject ev = n.optJSONObject("ev");
        JSONObject prev = old == null ? null : old.optJSONObject("ev");
        String overlay = n.optString("ov");
        if (v instanceof DropBox) {
            DropBox box = (DropBox) v;
            box.bind(n, ev);
            hasDropSources |= box.source;
        }
        if (v instanceof ScrollContainer) {
            ((ScrollContainer) v).setHandlerName(ev == null || disabled ? "" : ev.optString("scroll"));
        }
        if (!button && ev == null && prev == null && overlay.isEmpty()) return;
        if (v instanceof EditText && "input".equals(n.optString("t"))) {
            String submit = ev == null || disabled ? "" : ev.optString("submit");
            ((EditText) v).setOnEditorActionListener(submit.isEmpty() ? null : (tv, actionId, event) -> {
                dispatchEvent(submit, tv.getText().toString(), false);
                return true;
            });
        } else if (v instanceof Spinner) {
            Spinner sp = (Spinner) v;
            String change = ev == null || disabled ? "" : ev.optString("change");
            // Ignore delayed callbacks caused by binding the adapter or selection.
            sp.setOnItemSelectedListener(change.isEmpty() ? null : new AdapterView.OnItemSelectedListener() {
                private int last = sp.getSelectedItemPosition();
                @Override public void onItemSelected(AdapterView<?> parent, View view, int pos, long id) {
                    if (pos < 0 || pos == last || pos != sp.getSelectedItemPosition()) return;
                    last = pos;
                    Object item = sp.getSelectedItem();
                    if (item != null) dispatchEvent(change, item.toString(), false);
                }
                @Override public void onNothingSelected(AdapterView<?> parent) {}
            });
        } else if (v instanceof Switch || v instanceof CheckBox) {
            String toggle = ev == null || disabled ? "" : ev.optString("toggle", ev.optString("change"));
            ((android.widget.CompoundButton) v).setOnCheckedChangeListener(toggle.isEmpty() ? null :
                (b, checked) -> dispatchEvent(toggle, "", checked));
        }
        if ((ev != null && ev.has("drag")) || (prev != null && prev.has("drag"))) {
            String type = n.optString("ty");
            boolean vertical = "split-y".equals(type);
            String name = !disabled && ev != null && "div".equals(n.optString("t"))
                && (vertical || "split-x".equals(type)) ? ev.optString("drag") : "";
            if (splitDrag != null && splitDrag.handle == v
                    && (!name.equals(splitDrag.name) || vertical != splitDrag.vertical)) {
                splitDrag = null;
            }
            double origin = n.optDouble(vertical ? "y" : "x", 0);
            v.setOnTouchListener(name.isEmpty() ? null : (handle, event) -> {
                if (event.getActionMasked() == MotionEvent.ACTION_DOWN) {
                    if (!handle.isAttachedToWindow()) return false;
                    splitDrag = new SplitDrag(handle, event, name, vertical, origin);
                    handle.getParent().requestDisallowInterceptTouchEvent(true);
                    return true;
                }
                if (splitDrag == null || splitDrag.handle != handle) return false;
                splitDrag.update(event);
                return true;
            });
        }
        String value = n.optString("v");
        String click = ev == null || disabled ? "" : ev.optString("click");
        if (!click.isEmpty()) {
            v.setOnClickListener(x -> dispatchEvent(click, value, false));
        } else if (button || (prev != null && prev.has("click"))) {
            v.setOnClickListener(null);
            if (v instanceof FrameLayout || v instanceof ImageView || v.getClass() == TextView.class) {
                v.setClickable(false);
            }
        }
        if (button) {
            String menu = ev == null || disabled ? "" : ev.optString("contextmenu");
            v.setOnLongClickListener(menu.isEmpty() ? null : x -> {
                dispatchEvent(menu, value, false);
                return true; // Consume the gesture so releasing cannot also fire on:click.
            });
            v.setLongClickable(!menu.isEmpty());
        }
        if (!overlay.isEmpty()) {
            // Background siblings can be appended after the panel by a patch.
            // Keep the panel above them and eat taps in its padding.
            // With a modal open, Go disables unrelated popovers. An enabled
            // picker belongs to the dialog and must receive touches above it.
            int z = "dialog".equals(overlay) ? 20 : 16;
            if ("popover".equals(overlay) && !disabled) z = 24;
            v.setTranslationZ(dp(z));
            v.setClickable(true);
        }
    }

    private void patchView(int id, View v, JSONObject old, JSONObject n) {
        String tag = n.optString("t", "div");
        boolean disabled = n.optBoolean("dis", false);

        // Update frame only when coordinates or size changed.
        if (id == rootNodeId) {
            int newH = Math.max(1, dp(n.optDouble("h", heightDp)));
            ViewGroup.LayoutParams glp = v.getLayoutParams();
            if (glp instanceof FrameLayout.LayoutParams) {
                FrameLayout.LayoutParams flp = (FrameLayout.LayoutParams) glp;
                if (flp.height != newH || flp.topMargin != topInsetPx) {
                    flp.height = newH;
                    flp.topMargin = topInsetPx;
                    v.setLayoutParams(flp);
                }
            }
            int rootBg = n.optInt("bg", dark ? 0xFF0F172A : 0xFFF8FAFC);
            if (old == null || old.optInt("bg", 0) != n.optInt("bg", 0)) {
                setBackgroundColor(rootBg);
                if (themeListener != null) {
                    themeListener.onRootBackgroundChanged(rootBg, dark);
                }
            }
        } else if (v.getLayoutParams() instanceof FrameLayout.LayoutParams) {
            int nx = dp(n.optDouble("x", 0));
            int ny = dp(n.optDouble("y", 0));
            int nw = Math.max(1, dp(n.optDouble("w", 0)));
            int nh = Math.max(1, dp(n.optDouble("h", 0)));
            FrameLayout.LayoutParams flp = (FrameLayout.LayoutParams) v.getLayoutParams();
            if (flp.leftMargin != nx || flp.topMargin != ny || flp.width != nw || flp.height != nh) {
                flp.leftMargin = nx;
                flp.topMargin = ny;
                flp.width = nw;
                flp.height = nh;
                v.setLayoutParams(flp);
            }
        }

        boolean styleChanged = old == null
            || old.optInt("bg", 0) != n.optInt("bg", 0)
            || old.optInt("bd", 0) != n.optInt("bd", 0)
            || old.optDouble("bw", 0) != n.optDouble("bw", 0)
            || old.optDouble("r", 0) != n.optDouble("r", 0)
            || old.optInt("c", 0) != n.optInt("c", 0);

        switch (tag) {
            case "h1":
            case "h2":
            case "h3":
            case "p":
            case "span":
            case "label": {
                TextView tv = (TextView) v;
                String newTx = n.optString("tx", "");
                if (!tv.getText().toString().equals(newTx)) {
                    tv.setText(newTx);
                }
                if (styleChanged) {
                    tv.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                    boolean isBadge = n.optInt("bg", 0) != 0 || n.optDouble("r", 0) > 0 || n.optDouble("bw", 0) > 0;
                    if (isBadge) {
                        tv.setBackground(makeBg(n, Color.TRANSPARENT));
                    } else {
                        tv.setBackground(null);
                    }
                }
                break;
            }
            case "button": {
                Button btn = (Button) v;
                String newTx = n.optString("tx", "");
                if (!btn.getText().toString().equals(newTx)) {
                    btn.setText(newTx);
                }
                if (btn.isEnabled() == disabled) {
                    btn.setEnabled(!disabled);
                }
                if (styleChanged || (old != null && old.optBoolean("dis", false) != disabled)) {
                    btn.setTextColor(n.optInt("c", 0xFFFFFFFF));
                    btn.setBackground(makeButtonBg(n, 0xFF2563EB, disabled));
                }
                break;
            }
            case "input":
            case "textarea": {
                EditText et = (EditText) v;
                String newVal = n.optString("v", "");
                // Never stomp text if the native EditText already matches (preserves cursor & IME composition).
                if (!et.getText().toString().equals(newVal)) {
                    int sel = et.getSelectionStart();
                    et.setText(newVal);
                    int len = et.getText().length();
                    if (sel >= 0) {
                        et.setSelection(Math.min(sel, len));
                    }
                }
                et.setEnabled(!disabled);
                if (styleChanged) {
                    et.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                    et.setBackground(makeBg(n, dark ? 0xFF1E293B : 0xFFFFFFFF));
                }
                break;
            }
            case "select": {
                Spinner sp = (Spinner) v;
                String oldOp = old != null ? old.optString("op", "") : "";
                String newOp = n.optString("op", "");
                List<String> opts = splitOptions(newOp);
                if (!oldOp.equals(newOp)) {
                    final int fg = n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A);
                    final float fs = (float) n.optDouble("fs", 13);
                    ArrayAdapter<String> adapter = new ArrayAdapter<String>(getContext(), android.R.layout.simple_spinner_item, opts) {
                        @Override public View getView(int pos, View conv, ViewGroup parent) {
                            TextView tv = (TextView) super.getView(pos, conv, parent);
                            tv.setTextColor(fg);
                            tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, fs);
                            return tv;
                        }
                        @Override public View getDropDownView(int pos, View conv, ViewGroup parent) {
                            TextView tv = (TextView) super.getDropDownView(pos, conv, parent);
                            tv.setTextColor(dark ? 0xFFF1F5F9 : 0xFF0F172A);
                            tv.setBackgroundColor(dark ? 0xFF1E293B : 0xFFFFFFFF);
                            tv.setPadding(dp(12), dp(10), dp(12), dp(10));
                            return tv;
                        }
                    };
                    adapter.setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item);
                    sp.setAdapter(adapter);
                }
                int idx = opts.indexOf(n.optString("v", ""));
                if (idx >= 0 && sp.getSelectedItemPosition() != idx) {
                    sp.setSelection(idx, false);
                }
                sp.setEnabled(!disabled);
                if (styleChanged) {
                    sp.setBackground(makeBg(n, dark ? 0xFF1E293B : 0xFFFFFFFF));
                }
                break;
            }
            case "toggle": {
                Switch sw = (Switch) v;
                boolean ck = n.optBoolean("ck", false);
                if (sw.isChecked() != ck) {
                    sw.setChecked(ck);
                }
                sw.setEnabled(!disabled);
                break;
            }
            case "checkbox": {
                CheckBox cb = (CheckBox) v;
                String newTx = n.optString("tx", "");
                if (!cb.getText().toString().equals(newTx)) {
                    cb.setText(newTx);
                }
                boolean ck = n.optBoolean("ck", false);
                if (cb.isChecked() != ck) {
                    cb.setChecked(ck);
                }
                cb.setEnabled(!disabled);
                break;
            }
            case "progress": {
                ProgressBar pb = (ProgressBar) v;
                if (styleChanged) {
                    pb.setProgressDrawable(makeProgressDrawable(n));
                }
                int pr = (int) Math.max(0, Math.min(100, n.optDouble("pr", 0)));
                if (pb.getProgress() != pr) {
                    pb.setProgress(pr);
                }
                break;
            }
            case "canvas": {
                String value = n.optString("v", "");
                if (old == null || !value.equals(old.optString("v", ""))) {
                    ((SceneView) v).setScene(value);
                }
                if (styleChanged) v.setBackground(makeBg(n, Color.TRANSPARENT));
                break;
            }
            case "img": {
                ImageView iv = (ImageView) v;
                String oldSrc = old != null ? old.optString("src", "") : "";
                String newSrc = n.optString("src", "");
                if (!oldSrc.equals(newSrc)) {
                    iv.setImageBitmap(getCachedBitmap(newSrc));
                }
                break;
            }
            default: {
                if (styleChanged && (n.optInt("bg", 0) != 0 || n.optDouble("r", 0) > 0 || n.optDouble("bw", 0) > 0)) {
                    v.setBackground(makeBg(n, Color.TRANSPARENT));
                }
                break;
            }
        }

        bindActions(v, n, old);
        if (n.optBoolean("hop", false)) {
            v.setAlpha((float) n.optDouble("opac", 1.0));
        } else if (disabled && !"button".equals(tag)) {
            v.setAlpha(0.55f);
        } else {
            v.setAlpha(1.0f);
        }
        metaById.put(id, n);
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

    // Decode C1 once per value change. Keep the same size, operation and
    // field limits as canvas.Decode. An invalid scene clears all operations.
    private static final class SceneView extends View {
        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private int width, height;
        private int[] ops;

        SceneView(Context context) { super(context); }

        void setScene(String value) {
            ops = decode(value);
            invalidate();
        }

        private static int number(String field) {
            if (field.isEmpty() || field.length() > 4) return -1;
            int result = 0;
            for (int i = 0; i < field.length(); i++) {
                int d = field.charAt(i) - '0';
                if (d < 0 || d > 9) return -1;
                result = 10 * result + d;
            }
            return result;
        }

        private int[] decode(String value) {
            if (value.length() > 65536 || !value.startsWith("C1 ")) return null;
            String[] lines = value.split("\n", 1026);
            if (lines.length > 1025) return null;
            String[] size = lines[0].split(" ", 4);
            if (size.length != 3) return null;
            width = number(size[1]);
            height = number(size[2]);
            if (width < 1 || width > 8192 || height < 1 || height > 8192) return null;
            int[] result = new int[(lines.length - 1) * 7];
            for (int row = 1, i = 0; row < lines.length; row++, i += 7) {
                String[] fields = lines[row].split(" ", 8);
                if (fields.length != 7 || fields[0].length() != 1 || fields[6].length() != 6) return null;
                char kind = fields[0].charAt(0);
                int x = number(fields[1]), y = number(fields[2]);
                int a = number(fields[3]), b = number(fields[4]), stroke = number(fields[5]);
                if (x < 0 || x > width || y < 0 || y > height) return null;
                if (kind == 'L') {
                    if (a < 0 || a > width || b < 0 || b > height || stroke < 1 || stroke > 64) return null;
                } else if (kind == 'R' || kind == 'E') {
                    if (a <= 0 || a > width - x || b <= 0 || b > height - y || stroke != 0) return null;
                    a += x;
                    b += y;
                } else return null;
                int rgb = 0;
                for (int k = 0; k < 6; k++) {
                    char c = fields[6].charAt(k);
                    int digit = Character.digit(c, 16);
                    if (c > 127 || digit < 0) return null;
                    rgb = (rgb << 4) | digit;
                }
                result[i] = kind;
                result[i+1] = x;
                result[i+2] = y;
                result[i+3] = a;
                result[i+4] = b;
                result[i+5] = stroke;
                result[i+6] = 0xff000000 | rgb;
            }
            return result;
        }

        @Override protected void onDraw(Canvas canvas) {
            if (ops == null || ops.length == 0 || getWidth() == 0 || getHeight() == 0) return;
            float scale = Math.min((float) getWidth() / width, (float) getHeight() / height);
            int save = canvas.save();
            // Edge strokes may extend into the margins of a fitted scene.
            canvas.clipRect(0, 0, getWidth(), getHeight());
            canvas.translate((getWidth() - width * scale) / 2, (getHeight() - height * scale) / 2);
            canvas.scale(scale, scale);
            for (int i = 0; i < ops.length; i += 7) {
                paint.setColor(ops[i+6]);
                int x = ops[i+1], y = ops[i+2], right = ops[i+3], bottom = ops[i+4];
                switch (ops[i]) {
                    case 'L':
                        paint.setStrokeWidth(ops[i+5]);
                        canvas.drawLine(x, y, right, bottom, paint);
                        break;
                    case 'R': canvas.drawRect(x, y, right, bottom, paint); break;
                    case 'E': canvas.drawOval(x, y, right, bottom, paint); break;
                }
            }
            canvas.restoreToCount(save);
        }
    }

    // Divs remember only drop metadata. Legacy full trees can omit node IDs.
    private static final class DropBox extends FrameLayout {
        boolean disabled, source, target;
        String value, drop, over;

        DropBox(Context context) { super(context); }

        void bind(JSONObject node, JSONObject ev) {
            disabled = node.optBoolean("dis");
            boolean div = "div".equals(node.optString("t"));
            source = div && "drag-source".equals(node.optString("ty"));
            target = div && "drop-target".equals(node.optString("ty"));
            if (!source && !target) return;
            value = node.optString("v");
            drop = ev == null ? "" : ev.optString("drop");
            over = ev == null ? "" : ev.optString("dragover");
        }

        boolean valid() {
            return !disabled && !drop.isEmpty() && !value.isEmpty()
                && value.indexOf('\r') < 0 && value.indexOf('\n') < 0;
        }
    }

    // Follow the frontmost path only. Matching Z values use the last
    // sibling, including after a move patch. Native scrollers block
    // this lookup. A child such as a label can belong to a larger target.
    private DropBox dropHit(float x, float y, String handler) {
        if (x < 0 || y < 0 || x >= getWidth() || y >= getHeight()) return null;
        DropBox hit = null;
        ViewGroup parent = this;
        for (;;) {
            View front = null;
            for (int i = parent.getChildCount() - 1; i >= 0; i--) {
                View child = parent.getChildAt(i);
                if (child.getVisibility() != VISIBLE || child.getAlpha() == 0) continue;
                float dx = x - child.getX(), dy = y - child.getY();
                if (dx < 0 || dy < 0 || dx >= child.getWidth() || dy >= child.getHeight()) continue;
                if (front == null || child.getZ() > front.getZ()) front = child;
            }
            if (front == null) return hit;
            if (front instanceof ScrollView) return null;
            if (front instanceof DropBox) {
                DropBox box = (DropBox) front;
                if (box.disabled && (hit == null || box.target)) return null;
                if (handler == null && box.source) {
                    if (!box.valid()) return null;
                    hit = box;
                } else if (handler != null && box.target) {
                    if (!box.valid() || !handler.equals(box.drop)) return null;
                    hit = box;
                }
            }
            if (!(front instanceof ViewGroup)) return hit;
            x -= front.getX();
            y -= front.getY();
            parent = (ViewGroup) front;
        }
    }

    private final class DropGesture {
        final DropBox grip;
        final String value, handler, over;
        final float startX, startY;
        boolean active, cancelled;
        String target = "";

        DropGesture(DropBox grip, float x, float y) {
            this.grip = grip;
            value = grip.value;
            handler = grip.drop;
            over = grip.over;
            startX = x;
            startY = y;
        }

        boolean valid() {
            if (cancelled || !grip.isShown() || !grip.source || !grip.valid() || !value.equals(grip.value)
                    || !handler.equals(grip.drop) || !over.equals(grip.over)) return false;
            for (View v = grip; v instanceof DropBox; v = (View) v.getParent()) {
                if (((DropBox) v).disabled || v.getAlpha() == 0) return false;
            }
            return true;
        }

        void cancel() {
            dropGesture = null;
            if (!target.isEmpty() && !over.isEmpty()) sendEvent(over, value + "\n", false);
        }

        void update(MotionEvent event) {
            int action = event.getActionMasked();
            if (action == MotionEvent.ACTION_CANCEL || event.getPointerCount() != 1 || !valid()) {
                cancel();
                return;
            }
            if (action != MotionEvent.ACTION_MOVE && action != MotionEvent.ACTION_UP) return;
            float x = event.getX(), y = event.getY();
            float dx = x - startX, dy = y - startY;
            if (!active && dx*dx + dy*dy < 16*density*density) {
                if (action == MotionEvent.ACTION_UP) cancel();
                return;
            }
            active = true;
            DropBox box = dropHit(x, y, handler);
            String next = box == null ? "" : box.value;
            if (action == MotionEvent.ACTION_UP) {
                if (box == null) {
                    cancel();
                } else {
                    dropGesture = null;
                    sendEvent(handler, value + "\n" + next, false);
                }
            } else if (!target.equals(next)) {
                target = next;
                if (!over.isEmpty()) sendEvent(over, value + "\n" + next, false);
            }
        }
    }

    // Capture only dedicated grips. Every other touch stays with Android,
    // including buttons inside targets and native split divider gestures.
    @Override public boolean dispatchTouchEvent(MotionEvent event) {
        if (event.getActionMasked() == MotionEvent.ACTION_DOWN) {
            if (dropGesture != null) dropGesture.cancel();
            if (hasDropSources) {
                float x = event.getX(), y = event.getY();
                DropBox grip = dropHit(x, y, null);
                if (grip != null) {
                    dropGesture = new DropGesture(grip, x, y);
                    requestDisallowInterceptTouchEvent(true);
                    return true;
                }
            }
        } else if (dropGesture != null) {
            dropGesture.update(event);
            return true;
        }
        return super.dispatchTouchEvent(event);
    }

    // Keep the original axis and screen coordinate through layout patches.
    // A divider can move or reach a minimum size under the user's finger.
    private final class SplitDrag implements Runnable {
        final View handle;
        final String name;
        final boolean vertical;
        final double origin, start;
        int last, position;
        boolean pending, released;

        SplitDrag(View handle, MotionEvent event, String name, boolean vertical, double origin) {
            this.handle = handle;
            this.name = name;
            this.vertical = vertical;
            this.origin = origin;
            start = vertical ? event.getRawY() : event.getRawX();
            last = position = Math.max(0, (int) Math.round(origin));
        }

        void update(MotionEvent event) {
            int action = event.getActionMasked();
            if (action == MotionEvent.ACTION_CANCEL || event.getPointerCount() != 1) {
                splitDrag = null;
                return;
            }
            if (action != MotionEvent.ACTION_MOVE && action != MotionEvent.ACTION_UP) return;
            released = action == MotionEvent.ACTION_UP;
            double raw = vertical ? event.getRawY() : event.getRawX();
            position = Math.max(0, (int) Math.round(origin + (raw - start) / density));
            if (!pending) {
                if (position != last) {
                    pending = true;
                    handle.postOnAnimation(this);
                } else if (released) {
                    splitDrag = null;
                }
            }
        }

        @Override public void run() {
            if (splitDrag != this) return;
            if (!handle.isAttachedToWindow()) {
                splitDrag = null;
                return;
            }
            if (suppressEvents) {
                handle.postOnAnimation(this);
                return;
            }
            pending = false;
            if (released) splitDrag = null;
            if (position == last) return;
            last = position;
            dispatchEvent(name, Integer.toString(position), false);
        }
    }

    // The bridge may synchronously replace rows. Emit the latest logical
    // offset once per frame, outside the ScrollView's traversal and layout.
    private final class ScrollContainer extends ScrollView implements Runnable {
        private String handler = "";
        private int last;
        private boolean pending;

        ScrollContainer(Context ctx) {
            super(ctx);
        }

        void setHandlerName(String name) {
            if (name.equals(handler)) return;
            if (pending) removeCallbacks(this);
            pending = false;
            handler = name;
            last = offset();
        }

        private int offset() {
            return Math.max(0, Math.round(getScrollY() / density));
        }

        @Override protected void onScrollChanged(int x, int y, int oldX, int oldY) {
            super.onScrollChanged(x, y, oldX, oldY);
            if (!pending && y != oldY && !handler.isEmpty()) {
                pending = true;
                postOnAnimation(this);
            }
        }

        @Override public void run() {
            pending = false;
            if (!isAttachedToWindow() || handler.isEmpty() || offset() == last) return;
            // Another scroll event or control may have scheduled a patch
            // earlier in this frame. Retain the latest position until it ends.
            if (suppressEvents) {
                pending = true;
                postOnAnimation(this);
                return;
            }
            last = offset();
            dispatchEvent(handler, Integer.toString(last), false);
        }
    }

    // A lazy row may have no View, but its JSON still drives future mounts.
    // Index the original tree once. Each edit replaces the record in its
    // parent's array, preserving nested children omitted by an update op.
    private static final class RowSlot {
        final JSONArray siblings;
        int index;
        RowSlot(JSONArray siblings, int index) {
            this.siblings = siblings;
            this.index = index;
        }
    }

    private static final class VirtualRows {
        final int owner;
        final JSONArray children;
        final SparseArray<RowSlot> records = new SparseArray<>();
        final SparseArray<View> mounted = new SparseArray<>();
        boolean dirty;

        VirtualRows(int owner, JSONArray children) {
            this.owner = owner;
            this.children = children;
            index(children);
        }

        void index(JSONArray group) {
            if (group == null) return;
            for (int i = 0; i < group.length(); i++) {
                JSONObject n = group.optJSONObject(i);
                if (n == null) continue;
                int id = n.optInt("id", -1);
                if (id > 0) records.put(id, new RowSlot(group, i));
                index(n.optJSONArray("ch"));
            }
        }

        void forget(JSONObject n) {
            if (n == null) return;
            records.remove(n.optInt("id", -1));
            JSONArray nested = n.optJSONArray("ch");
            if (nested == null) return;
            for (int i = 0; i < nested.length(); i++) forget(nested.optJSONObject(i));
        }

        // An insertion, removal or move changes only sibling positions.
        // Descendant arrays and mounted views stay keyed by node identity.
        void reindex(JSONArray group, int start, int end) {
            for (int i = start; i < end; i++) {
                JSONObject child = group.optJSONObject(i);
                if (child == null) continue;
                RowSlot slot = records.get(child.optInt("id", -1));
                if (slot != null) slot.index = i;
            }
        }

        boolean apply(String op, int id, int pid, int idx, JSONObject node) throws JSONException {
            if ("c".equals(op) && node != null) {
                JSONArray group = children;
                if (pid != owner) {
                    RowSlot at = records.get(pid);
                    if (at == null) return false;
                    JSONObject parent = at.siblings.getJSONObject(at.index);
                    group = parent.optJSONArray("ch");
                    if (group == null) {
                        group = new JSONArray();
                        parent.put("ch", group);
                    }
                }
                // Nested lists share the same underlying JSON. A parent list
                // may already have inserted this child into the array.
                idx = Math.min(idx, group.length());
                if (group.optJSONObject(idx) != node) {
                    for (int i = group.length(); i > idx; i--) group.put(i, group.get(i - 1));
                    group.put(idx, node);
                }
                records.put(id, new RowSlot(group, idx));
                reindex(group, idx + 1, group.length());
                index(node.optJSONArray("ch"));
                dirty |= pid == owner;
                return pid == owner;
            }
            if (id == owner) dirty = true;
            RowSlot slot = records.get(id);
            if (slot == null) return false;
            JSONArray group = slot.siblings;
            int from = slot.index;
            JSONObject old = group.optJSONObject(from);
            if ("r".equals(op)) {
                // If an enclosing list already removed this subtree, reindex
                // surviving descendants to avoid retaining detached JSON.
                if (old == null || old.optInt("id") != id) {
                    records.clear();
                    index(children);
                } else {
                    forget(old);
                    group.remove(from);
                    reindex(group, from, group.length());
                }
                if (pid == owner) mounted.remove(id);
            } else if ("m".equals(op)) {
                idx = Math.min(idx, group.length() - 1);
                // Other active virtual ancestors can share this child array.
                if (old != null && old.optInt("id") == id && idx != from) {
                    int step = idx > from ? 1 : -1;
                    for (int i = from; i != idx; i += step) group.put(i, group.get(i + step));
                    group.put(idx, old);
                }
                reindex(group, Math.min(idx, from), Math.max(idx, from) + 1);
                dirty |= pid == owner;
                return pid == owner;
            } else if ("u".equals(op) && node != null) {
                if (old.has("ch")) node.put("ch", old.getJSONArray("ch"));
                group.put(from, node);
            }
            dirty |= pid == owner;
            return false;
        }
    }

    private void syncVirtualChildren(FrameLayout box, VirtualRows rows, int scrollY, int viewH) {
        JSONArray ch = rows.children;
        SparseArray<View> mounted = rows.mounted;
        int overscan = dp(160);
        int topBound = scrollY - overscan;
        int botBound = scrollY + viewH + overscan;
        int position = 0;
        for (int i = 0; i < ch.length(); i++) {
            JSONObject c = ch.optJSONObject(i);
            if (c == null) continue;
            int cy = dp(c.optDouble("y", 0));
            int chPx = Math.max(1, dp(c.optDouble("h", 0)));
            boolean visible = (cy + chPx) >= topBound && cy <= botBound;
            int id = c.optInt("id", 0);
            // Legacy full trees have no IDs and never receive patch operations.
            int key = id > 0 ? id : ~i;
            View cur = mounted.get(key);
            if (visible && cur == null) {
                View child = buildView(c);
                FrameLayout.LayoutParams clp = new FrameLayout.LayoutParams(
                    Math.max(1, dp(c.optDouble("w", 0))),
                    chPx
                );
                clp.leftMargin = dp(c.optDouble("x", 0));
                clp.topMargin = cy;
                box.addView(child, position++, clp);
                mounted.put(key, child);
            } else if (visible) {
                moveChild(box, cur, position++);
            } else if (cur != null) {
                unregisterSubtree(cur);
                box.removeView(cur);
                mounted.remove(key);
            }
        }
    }

    // Install one watcher for the lifetime of an input. Incremental updates
    // can add, replace or remove its handler without recreating the field.
    private void watchText(EditText field, int id, JSONObject initialEvents) {
        field.addTextChangedListener(new TextWatcher() {
            @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
            @Override public void onTextChanged(CharSequence s, int start, int before, int count) {}
            @Override public void afterTextChanged(Editable s) {
                if (suppressEvents || !field.isEnabled()) return;
                JSONObject events = initialEvents;
                if (id > 0) {
                    if (viewsById.get(id) != field) return;
                    events = metaById.get(id).optJSONObject("ev");
                }
                if (events != null) dispatchEvent(events.optString("change"), s.toString(), false);
            }
        });
    }

    private View buildView(JSONObject n) {
        Context ctx = getContext();
        String tag = n.optString("t", "div");
        JSONObject ev = n.optJSONObject("ev");
        boolean disabled = n.optBoolean("dis", false);
        int nodeId = n.optInt("id", -1);
        int viewIdTag = nodeId > 0 ? nodeId : nodeSeq++;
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
                watchText(et, nodeId, ev);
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
                watchText(et, nodeId, ev);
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
                v = sw;
                break;
            }
            case "checkbox": {
                CheckBox cb = new CheckBox(ctx);
                cb.setText(n.optString("tx", ""));
                cb.setChecked(n.optBoolean("ck", false));
                cb.setTextColor(n.optInt("c", dark ? 0xFFF1F5F9 : 0xFF0F172A));
                cb.setEnabled(!disabled);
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
            case "canvas": {
                SceneView scene = new SceneView(ctx);
                scene.setBackground(makeBg(n, Color.TRANSPARENT));
                scene.setScene(n.optString("v", ""));
                v = scene;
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
                FrameLayout box = new DropBox(ctx);
                JSONArray ch = n.optJSONArray("ch");
                // A bound list already has a Go-managed window with spacers.
                boolean bound = ev != null && !ev.optString("scroll").isEmpty();
                VirtualRows rows = scrollY && !bound && ch != null && ch.length() > 24 ? new VirtualRows(nodeId, ch) : null;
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
                if (rows != null) {
                    ScrollView sv = new ScrollContainer(ctx);
                    sv.setBackground(makeBg(n, Color.TRANSPARENT));
                    int viewH = Math.max(1, dp(n.optDouble("h", 0)));
                    sv.addView(box, new FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        Math.max(viewH, dp(docH))
                    ));
                    // ScrollView measures an unbounded child. Keep the full
                    // range even when only the first few rows are mounted.
                    box.setMinimumHeight(dp(docH));
                    if (nodeId > 0) virtualLists.put(nodeId, rows);
                    syncVirtualChildren(box, rows, 0, viewH);
                    sv.setOnScrollChangeListener((view, scrollX, curY, oldX, oldY) ->
                        syncVirtualChildren(box, rows, curY, view.getHeight()));
                    if (nodeId > 0) {
                        containersById.put(nodeId, box);
                    }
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
                        ScrollView sv = new ScrollContainer(ctx);
                        sv.setBackground(makeBg(n, Color.TRANSPARENT));
                        sv.addView(box, new FrameLayout.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT,
                            Math.max(dp(n.optDouble("h", 0)), dp(docH))
                        ));
                        if (nodeId > 0) {
                            containersById.put(nodeId, box);
                        }
                        v = sv;
                    } else {
                        if (n.optInt("bg", 0) != 0 || n.optDouble("r", 0) > 0 || n.optDouble("bw", 0) > 0) {
                            box.setBackground(makeBg(n, Color.TRANSPARENT));
                        }
                        if (nodeId > 0) {
                            containersById.put(nodeId, box);
                        }
                        v = box;
                    }
                }
                break;
            }
        }

        bindActions(v, n, null);
        v.setTag(viewIdTag);
        if (nodeId > 0) {
            viewsById.put(nodeId, v);
            metaById.put(nodeId, n);
        }
        if (n.optBoolean("hop", false)) {
            v.setAlpha((float) n.optDouble("opac", 1.0));
        } else if (disabled && !"button".equals(tag)) {
            v.setAlpha(0.55f);
        }
        return v;
    }
}
