package dev.tailnative.overlaycheck;

import android.app.Activity;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.os.Bundle;
import android.os.SystemClock;
import android.util.Log;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewConfiguration;
import android.view.inputmethod.EditorInfo;
import android.widget.EditText;
import android.widget.Spinner;
import android.widget.CheckBox;
import android.widget.Switch;
import android.widget.ScrollView;
import android.widget.TextView;
import dev.tailnative.TailNativeView;
import org.json.JSONObject;

// Real button gestures, frame hit testing and handler replacement on Android.
// Every input event is sent directly to this Activity's own view hierarchy.
public final class TailNativeActivity extends Activity implements TailNativeView.Bridge {
    private static final String BUTTON = "{id:2,t:button,w:180,h:60,v:A,ev:{click:tap,contextmenu:hold}}";
    private static final String LABEL = "{id:3,t:label,w:180,h:60,y:80,v:B,ev:{click:open}}";
    private TailNativeView view;
    private String frame, events = "";
    private long down;

    public String render(float w, float h, boolean dark) { return frame; }
    public String event(String name, String value, boolean checked, float w, float h, boolean dark) {
        events += name + "/" + value + " ";
        if ("hover".equals(name) && !value.endsWith("\n")) {
            // Rerender the source while the pointer is captured.
            return "[{op:u,id:61,n:" + source("card", "hover", false) + "}]";
        }
        if ("move".equals(name)) {
            // Replace the first row with a spacer and mount one more at the end.
            return "[{op:r,id:10,pid:9},{op:c,id:90,pid:9,n:{id:90,w:180,h:40}},"
                + "{op:c,id:36,pid:9,idx:26,n:{id:36,y:1040,w:180,h:40}},"
                + "{op:u,id:80,n:{id:80,y:1080,w:180,h:920}}]";
        }
        if ("horizontal".equals(name)) {
            // Simulate a clamped layout. Further moves use the original anchor.
            return updateHandle("split-x", "horizontal", false, Math.min(90, Integer.parseInt(value)));
        }
        return "";
    }

    private void show(String json, Runnable check) {
        frame = json;
        view.render();
        view.postDelayed(check, 100);
    }

    private void touch(int action) {
        touch(action, 30, 30);
    }

    private void touch(int action, int x, int y) {
        long now = SystemClock.uptimeMillis();
        if (action == MotionEvent.ACTION_DOWN) down = now;
        MotionEvent ev = MotionEvent.obtain(down, now, action, dp(x), dp(y), 0);
        view.dispatchTouchEvent(ev);
        ev.recycle();
    }

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        view = new TailNativeView(this, this);
        setContentView(view);
        view.post(() -> show("{id:1,w:360,h:500,ch:[" + BUTTON + "," + LABEL + "]}", () -> {
            touch(MotionEvent.ACTION_DOWN);
            view.postDelayed(() -> {
                touch(MotionEvent.ACTION_UP);
                view.postDelayed(this::rebind, 100);
            }, ViewConfiguration.getLongPressTimeout() + 250);
        }));
    }

    private void rebind() {
        View button = view.findViewWithTag(2);
        View label = view.findViewWithTag(3);
        button.performClick();
        label.performClick();
        show("[{op:u,id:2,n:{id:2,t:button,w:180,h:60,v:C,ev:{contextmenu:changed}}},"
            + "{op:u,id:3,n:{id:3,t:label,w:180,h:60,dis:true,ev:{click:open}}}]", () -> {
            button.performLongClick();
            label.performClick();
            show("[{op:u,id:2,n:{id:2,t:button,w:180,h:60,dis:true,ev:{contextmenu:changed}}},"
                + "{op:u,id:3,n:{id:3,t:label,w:180,h:60}}]", () -> {
                button.performLongClick();
                label.performClick();
                show("[{op:u,id:2,n:{id:2,t:button,w:180,h:60,ev:{click:restored}}}]", () -> {
                    if (button.isLongClickable()) events += "stale-long ";
                    testPanel(0);
                });
            });
        });
    }

    private void testPanel(int i) {
        String[] kinds = {"dialog", "toast", "popover", "menu"};
        if (i == kinds.length) {
            testPicker();
            return;
        }
        // Recreate the background after the panel, then tap its covered part.
        String panel = "{id:4,ov:" + kinds[i] + ",w:180,h:60}";
        show("{id:1,w:360,h:500,ch:[" + BUTTON + "," + panel + "]}", () ->
            show("[{op:r,id:2,pid:1},{op:c,id:2,pid:1,n:" + BUTTON + "}]", () -> {
                touch(MotionEvent.ACTION_DOWN);
                touch(MotionEvent.ACTION_UP);
                view.postDelayed(() -> testPanel(i+1), 100);
            }));
    }

    // Dialog-owned popovers are rooted beside the dialog. A disabled
    // page-level popover must remain below it even when appended last.
    private void testPicker() {
        String modal = "{id:4,ov:dialog,w:300,h:220,ch:["
            + "{id:5,t:button,w:180,h:60,v:d,ev:{click:dialog}},"
            + "{id:6,t:input,y:80,w:180,h:48,ev:{change:edit,submit:accept}}]}";
        String picker = "{id:7,ov:popover,w:180,h:60,ch:["
            + "{id:8,t:button,w:180,h:60,v:p,ev:{click:pick}}]}";
        show("{id:1,w:360,h:500,ch:[" + modal + "," + picker + "]}", () -> {
            touch(MotionEvent.ACTION_DOWN);
            touch(MotionEvent.ACTION_UP);
            view.postDelayed(() -> show("[{op:u,id:7,n:{id:7,ov:popover,w:180,h:60,dis:true}},"
                + "{op:u,id:8,n:{id:8,t:button,w:180,h:60,v:p,dis:true,ev:{click:pick}}}]", () -> {
                touch(MotionEvent.ACTION_DOWN);
                touch(MotionEvent.ACTION_UP);
                view.postDelayed(this::testInput, 100);
            }), 100);
        });
    }

    private void testInput() {
        EditText field = (EditText) view.findViewWithTag(6);
        field.setShowSoftInputOnFocus(false);
        field.requestFocus();
        field.setText("ab");
        field.setSelection(1);
        String input = "{op:u,id:6,n:{id:6,t:input,y:80,w:180,h:48,ev:{change:edit,submit:accept}";
        show("[" + input + ",v:ab}}]", () -> {
            if (!field.hasFocus() || field.getSelectionStart() != 1) events += "lost-caret ";
            field.onEditorAction(EditorInfo.IME_ACTION_DONE);
            show("[" + input + "}}]", () -> {
                if (view.findViewWithTag(6) != field || !field.hasFocus() || field.length() != 0
                        || field.getSelectionStart() != 0) events += "failed-clear ";
                testScroll();
            });
        });
    }

    private String list(String attrs) {
        StringBuilder rows = new StringBuilder();
        for (int i = 0; i < 26; i++) {
            rows.append("{id:").append(10+i).append(",y:").append(40*i).append(",w:180,h:40},");
        }
        return "{id:1,w:360,h:500,ch:[{id:9,sy:true,w:180,h:120," + attrs
            + "ch:[" + rows + "{id:80,y:1040,w:180,h:960}]}]}";
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private void changeScroll(String attrs, Runnable check) {
        show("[{op:u,id:9,n:{id:9,sy:true,w:180,h:120," + attrs + "}}]", check);
    }

    private void testScroll() {
        show(list("ev:{scroll:move},"), () -> {
            ScrollView sv = (ScrollView) view.findViewWithTag(9);
            // Go already windowed these rows, so the renderer must keep all 26.
            if (view.findViewWithTag(35) == null) events += "double-window ";
            sv.scrollTo(0, dp(12));
            sv.scrollTo(0, dp(60));
            sv.scrollTo(0, dp(140));
            if (events.contains("move/")) events += "synchronous ";
            view.postDelayed(() -> {
                if (sv != view.findViewWithTag(9) || sv.getScrollY() != dp(140)
                        || view.findViewWithTag(10) != null || view.findViewWithTag(36) == null
                        || sv.getChildAt(0).getHeight() != dp(2000)) events += "lost-window ";
                sv.scrollTo(0, dp(500));
                changeScroll("ev:{scroll:latest}", () -> {
                    sv.scrollTo(0, dp(600));
                    view.postDelayed(() -> testScrollRemoval(sv), 100);
                });
            }, 120);
        });
    }

    private void testScrollRemoval(ScrollView sv) {
        sv.scrollTo(0, dp(700));
        changeScroll("ev:{scroll:latest},dis:true", () -> {
            sv.scrollTo(0, dp(800));
            view.postDelayed(() -> changeScroll("ev:{scroll:restored}", () -> {
                sv.scrollTo(0, 0);
                view.postDelayed(() -> {
                    sv.scrollTo(0, dp(90));
                    changeScroll("bg:0", () -> {
                        sv.scrollTo(0, dp(200));
                        view.postDelayed(() -> changeScroll("ev:{scroll:removed}", () -> {
                            sv.scrollTo(0, dp(400));
                            show("[{op:r,id:9,pid:1}]", () -> show(list(""), this::testLegacyScroll));
                        }), 100);
                    });
                }, 100);
            }), 100);
        });
    }

    private void testLegacyScroll() {
        ScrollView sv = (ScrollView) view.findViewWithTag(9);
        if (view.findViewWithTag(35) != null) events += "legacy-window ";
        sv.scrollTo(0, dp(960));
        view.postDelayed(() -> {
            if (sv.getScrollY() != dp(960) || view.findViewWithTag(35) == null
                    || view.findViewWithTag(10) != null) events += "legacy-scroll ";
            testVirtualChanges(sv);
        }, 100);
    }

    private void testVirtualChanges(ScrollView sv) {
        // The first row is currently offscreen. The last row is mounted.
        show("[{op:u,pid:9,id:10,n:{id:10,w:180,h:40,ev:{click:first}}},"
            + "{op:u,pid:9,id:35,n:{id:35,y:1000,w:180,h:40,ev:{click:last}}},"
            + "{op:c,pid:10,id:201,n:{id:201,t:button,w:100,h:36,ev:{click:added}}},"
            + "{op:c,pid:9,id:202,idx:27,n:{id:202,t:button,w:100,h:36,y:2100,ev:{click:more}}}]", () -> {
            if (view.findViewWithTag(202) != null) events += "eager-row ";
            sv.scrollTo(0, 0);
            view.postDelayed(() -> {
                View first = view.findViewWithTag(10);
                View child = view.findViewWithTag(201);
                if (first != null) first.performClick();
                if (child != null) child.performClick();
                sv.scrollTo(0, dp(960));
                view.postDelayed(() -> {
                    View last = view.findViewWithTag(35);
                    if (last != null) last.performClick();
                    sv.scrollTo(0, dp(2016));
                    view.postDelayed(() -> {
                        View extra = view.findViewWithTag(202);
                        if (extra != null) extra.performClick();
                        show("[{op:r,pid:9,id:202},{op:r,pid:10,id:201}]", () -> {
                            sv.scrollTo(0, 0);
                            view.postDelayed(() -> {
                                if (view.findViewWithTag(201) != null || view.findViewWithTag(202) != null)
                                    events += "stale-row ";
                                testDrag();
                            }, 100);
                        });
                    }, 100);
                }, 100);
            }, 100);
        });
    }

    private String handle(String axis, String name, boolean disabled, int origin) {
        String rect = "split-y".equals(axis) ? "w:200,h:12,y:" : "w:12,h:200,x:";
        return "{id:50,t:div,ty:'" + axis + "',dis:" + disabled + ",ev:{drag:" + name + "},"
            + rect + origin + "}";
    }

    private String updateHandle(String axis, String name, boolean disabled, int origin) {
        return "[{op:u,id:50,n:" + handle(axis, name, disabled, origin) + "}]";
    }

    private void testDrag() {
        show("{id:1,w:360,h:500,ch:[" + handle("split-x", "horizontal", false, 60) + "]}", () -> {
            View grip = view.findViewWithTag(50);
            touch(MotionEvent.ACTION_DOWN, 66, 20);
            touch(MotionEvent.ACTION_MOVE, 116, 50);
            view.postDelayed(() -> {
                if (view.findViewWithTag(50) != grip || grip.getLeft() != dp(90)) events += "lost-grip ";
                touch(MotionEvent.ACTION_MOVE, 116, 10);
                touch(MotionEvent.ACTION_MOVE, 146, 10);
                view.postDelayed(() -> {
                    touch(MotionEvent.ACTION_UP, 126, 10);
                    view.postDelayed(this::testVertical, 100);
                }, 100);
            }, 100);
        });
    }

    private void testVertical() {
        show(updateHandle("split-y", "vertical", false, 40), () -> {
            touch(MotionEvent.ACTION_DOWN, 66, 46);
            touch(MotionEvent.ACTION_MOVE, 100, 10);
            view.postDelayed(() -> {
                touch(MotionEvent.ACTION_MOVE, 66, 1);
                touch(MotionEvent.ACTION_UP, 66, 1);
                view.postDelayed(this::testCancel, 100);
            }, 100);
        });
    }

    private void testCancel() {
        touch(MotionEvent.ACTION_DOWN, 25, 46);
        touch(MotionEvent.ACTION_MOVE, 25, 78);
        touch(MotionEvent.ACTION_CANCEL, 25, 90);
        touch(MotionEvent.ACTION_DOWN, 25, 46);
        touch(MotionEvent.ACTION_MOVE, 25, 78);
        show(updateHandle("split-y", "newName", false, 40), () -> {
            touch(MotionEvent.ACTION_UP, 25, 90);
            touch(MotionEvent.ACTION_DOWN, 25, 46);
            touch(MotionEvent.ACTION_MOVE, 25, 78);
            show(updateHandle("split-y", "newName", true, 40), () -> {
                touch(MotionEvent.ACTION_UP, 25, 90);
                touch(MotionEvent.ACTION_DOWN, 25, 46);
                touch(MotionEvent.ACTION_MOVE, 25, 100);
                touch(MotionEvent.ACTION_UP, 25, 100);
                show(updateHandle("split-x", "removed", false, 60), () -> {
                    View grip = view.findViewWithTag(50);
                    touch(MotionEvent.ACTION_DOWN, 66, 20);
                    touch(MotionEvent.ACTION_MOVE, 100, 20);
                    show("[{op:r,id:50,pid:1}]", () -> {
                        touch(MotionEvent.ACTION_UP, 120, 20);
                        long now = SystemClock.uptimeMillis();
                        MotionEvent ev = MotionEvent.obtain(now, now, MotionEvent.ACTION_DOWN, 1, 1, 0);
                        if (grip.dispatchTouchEvent(ev)) events += "detached-grip ";
                        ev.recycle();
                        view.postDelayed(this::testDrop, 100);
                    });
                });
            });
        });
    }

    private String source(String value, String over, boolean disabled) {
        return "{id:61,t:div,ty:'drag-source',x:8,y:8,w:52,h:44,v:'" + value + "',dis:" + disabled
            + ",ev:{drop:moveCard,dragover:'" + over + "'}}";
    }

    private String target(int id, int y, String value, String attrs) {
        return "{id:" + id + ",t:div,ty:'drop-target',x:110,y:" + y + ",w:100,h:36,v:'"
            + value + "',ev:{drop:moveCard}" + attrs + "}";
    }

    private void dragTo(int x, int y) {
        touch(MotionEvent.ACTION_DOWN, 34, 38);
        touch(MotionEvent.ACTION_MOVE, x, y);
        touch(MotionEvent.ACTION_UP, x, y);
    }

    private void testDrop() {
        String decorated = source("card", "hover", false);
        decorated = decorated.substring(0, decorated.length() - 1)
            + ",ch:[{id:62,t:div,w:52,h:44,bg:4294967295}]}";
        String panel = "{id:70,ov:popover,w:100,h:36,x:110,y:280}";
        // A nested source, a button covering the target and a panel drawn
        // before another target exercise hit order, clipping and elevation.
        show("{id:1,w:360,h:500,ch:[{id:60,t:div,ty:'drop-target',v:card,ev:{drop:moveCard},"
            + "x:10,y:10,w:80,h:80,ch:[" + decorated + "]},"
            + target(63, 0, "ready", ",ch:[{id:64,t:button,w:100,h:36}]") + ","
            + target(65, 40, "blocked", ",dis:true") + ","
            + target(66, 80, "wrong", "").replace("moveCard", "other") + ","
            + target(67, 120, "", "") + ","
            + target(68, 160, "bad\\nid", "") + ","
            + target(69, 200, "hidden", ",hop:true,opac:0") + ","
            + panel + "," + target(71, 280, "covered", "") + ","
            + target(72, 320, "done", "") + "]}", () -> {
                View grip = view.findViewWithTag(61);
                dragTo(36, 38); // below the four-dp threshold
                touch(MotionEvent.ACTION_DOWN, 34, 38);
                touch(MotionEvent.ACTION_MOVE, 120, 20);
                if (view.findViewWithTag(61) != grip) events += "lost-source ";
                touch(MotionEvent.ACTION_MOVE, 125, 20);
                touch(MotionEvent.ACTION_MOVE, 100, 20);
                touch(MotionEvent.ACTION_MOVE, 120, 340);
                touch(MotionEvent.ACTION_CANCEL, 120, 340);
                dragTo(120, 20);
                dragTo(50, 38); // source and destination may share a value
                for (int y : new int[]{60, 100, 140, 180, 220, 300}) dragTo(120, y);
                view.postDelayed(this::testDropRemoval, 100);
            });
    }

    private void testDropRemoval() {
        touch(MotionEvent.ACTION_DOWN, 34, 38);
        touch(MotionEvent.ACTION_MOVE, 120, 340);
        show("[{op:r,id:72,pid:1}]", () -> {
            touch(MotionEvent.ACTION_UP, 120, 340);
            // Reusing the same view for different data ends the old drag,
            // even if the source is restored before the next pointer event.
            touch(MotionEvent.ACTION_DOWN, 34, 38);
            touch(MotionEvent.ACTION_MOVE, 120, 20);
            show("[{op:u,id:61,n:" + source("other", "hover", false) + "}]", () ->
                show("[{op:u,id:61,n:" + source("card", "hover", false) + "}]", () -> {
                    touch(MotionEvent.ACTION_UP, 120, 20);
                    testDropRebind();
                }));
        });
    }

    private void testDropRebind() {
        touch(MotionEvent.ACTION_DOWN, 34, 38);
        touch(MotionEvent.ACTION_MOVE, 120, 20);
        show("[{op:u,id:61,n:" + source("card", "hover", true) + "}]", () -> {
            touch(MotionEvent.ACTION_UP, 120, 20);
            dragTo(120, 20);
            show("[{op:u,id:61,n:" + source("new", "", false) + "}]", () -> {
                dragTo(120, 20);
                touch(MotionEvent.ACTION_DOWN, 34, 38);
                show("[{op:r,id:61,pid:60}]", () -> {
                    touch(MotionEvent.ACTION_UP, 120, 20);
                    view.postDelayed(this::testCanvas, 100);
                });
            });
        });
    }

    private String drawing(int w, int h, String value) {
        return "{id:71,t:canvas,w:" + w + ",h:" + h + ",v:" + JSONObject.quote(value) + "}";
    }

    private String updateDrawing(int w, int h, String value) {
        return "[{op:u,id:71,n:" + drawing(w, h, value) + "}]";
    }

    private Bitmap renderCanvas(View scene) {
        Bitmap out = Bitmap.createBitmap(scene.getWidth(), scene.getHeight(), Bitmap.Config.ARGB_8888);
        scene.draw(new Canvas(out));
        return out;
    }

    private void testCanvas() {
        String shapes = "C1 100 100\nR 0 0 100 100 0 eE0000\nE 0 0 50 50 0 00ee00\nL 10 80 90 80 4 0000ee"
            + "\nL 0 10 0 90 12 66aa22";
        show("{id:1,w:360,h:300,ch:[" + drawing(200,100,shapes) + "]}", () -> {
            View scene = view.findViewWithTag(71);
            Bitmap frame = renderCanvas(scene);
            if (frame.getPixel(dp(15),dp(50)) != 0 || frame.getPixel(dp(75),dp(25)) != 0xff00ee00
                    || frame.getPixel(dp(55),dp(5)) != 0xffee0000
                    || frame.getPixel(dp(100),dp(80)) != 0xff0000ee) events += "bad-shapes ";
            // The left edge maps to x=50. Both halves of its 12-point stroke
            // must remain visible, with transparent space beyond x=44.
            if (frame.getPixel(dp(47),dp(50)) != 0xff66aa22 || frame.getPixel(dp(53),dp(50)) != 0xff66aa22
                    || frame.getPixel(dp(42),dp(50)) != 0) events += "clipped-edge ";
            frame.recycle();
            show(updateDrawing(100,200,shapes), () -> {
                Bitmap resized = renderCanvas(scene);
                if (scene != view.findViewWithTag(71) || scene.getHeight() != dp(200)
                        || resized.getPixel(dp(25),dp(25)) != 0
                        || resized.getPixel(dp(25),dp(75)) != 0xff00ee00) events += "bad-resize ";
                resized.recycle();
                StringBuilder many = new StringBuilder("C1 8192 8192");
                for (int i = 0; i < 1024; i++) many.append("\nR 0 0 8192 8192 0 2288bb");
                show(updateDrawing(100,200,many.toString()), () -> {
                    Bitmap patched = renderCanvas(scene);
                    if (scene != view.findViewWithTag(71)
                            || patched.getPixel(dp(25),dp(75)) != 0xff2288bb) events += "bad-redraw ";
                    patched.recycle();
                    // A bad final operation must clear the entire previous scene.
                    for (String bad : new String[] { "L 0 0 90 90 0 ff0000", "L 0 0 0 101 1 aabbcc",
                            "L 0 0 100 90 65 ff0000", "R 1 1 100 30 0 000000", "R 0 0 10 10 1 000000",
                            "E 0 0 0 12 0 112233", "E 1 2 3 4 0 0000zz", "E 1 2 3 4 0 001122 ", "" }) {
                        rejectDrawing(scene, shapes + "\n" + bad);
                    }
                    rejectDrawing(scene, many + "\nL 0 0 1 1 1 000000");
                    rejectDrawing(scene, "C1 8193 8192\nR 0 0 8192 8192 0 ee0000");
                    testFormRebind();
                });
            });
        });
    }

    private void rejectDrawing(View scene, String invalid) {
        frame = updateDrawing(100,200,invalid);
        view.render();
        Bitmap cleared = renderCanvas(scene);
        if (scene != view.findViewWithTag(71)
                || cleared.getPixel(dp(25),dp(75)) != 0) events += "bad-rejection ";
        cleared.recycle();
    }

    private void testFormRebind() {
        show("{id:1,w:360,h:500,ch:["
            + "{id:101,t:input,w:160,h:50,ev:{change:old,submit:old}},"
            + "{id:102,t:textarea,y:50,w:160,h:60},"
            + "{id:103,t:toggle,y:110,w:160,h:50,ev:{toggle:old}},"
            + "{id:104,t:checkbox,y:160,w:160,h:50,ev:{change:old}},"
            + "{id:105,t:select,y:210,w:160,h:50,op:'alpha|beta',v:alpha,ev:{change:old}}]}", () -> {
            EditText input = (EditText) view.findViewWithTag(101);
            EditText memo = (EditText) view.findViewWithTag(102);
            Switch toggle = (Switch) view.findViewWithTag(103);
            CheckBox box = (CheckBox) view.findViewWithTag(104);
            Spinner select = (Spinner) view.findViewWithTag(105);
            show("[{op:u,id:101,n:{id:101,t:input,w:160,h:50,ev:{change:newInput,submit:newSubmit}}},"
                + "{op:u,id:102,n:{id:102,t:textarea,y:50,w:160,h:60,ev:{change:note}}},"
                + "{op:u,id:103,n:{id:103,t:toggle,y:110,w:160,h:50,ev:{toggle:on}}},"
                + "{op:u,id:104,n:{id:104,t:checkbox,y:160,w:160,h:50}},"
                + "{op:u,id:105,n:{id:105,t:select,y:210,w:160,h:50,op:'red|green|blue',v:red,ev:{change:color}}}]", () -> {
                input.setText("x");
                input.onEditorAction(EditorInfo.IME_ACTION_DONE);
                memo.setText("draft");
                toggle.performClick();
                box.performClick();
                select.setSelection(2);
                view.postDelayed(() -> {
                    show("{broken", () -> {
                        if (view.findViewWithTag(102) != memo || !"draft".contentEquals(memo.getText())) {
                            events += "lost-good-frame ";
                        }
                        show("[broken", () -> {
                            if (view.findViewWithTag(102) != memo || !"draft".contentEquals(memo.getText())) {
                                events += "lost-good-patch ";
                            }
                            testSiblingOrder();
                        });
                    });
                }, 150);
            });
        });
    }

    private void expectOrder(ViewGroup group, int... ids) {
        for (int i = 0; i < ids.length; i++) {
            View child = group.getChildAt(i);
            if (child == null || !Integer.valueOf(ids[i]).equals(child.getTag())) {
                events += "order/" + ids[i] + "@" + i + " ";
                return;
            }
        }
    }

    private void testSiblingOrder() {
        show("{id:1,w:360,h:500,ch:[{id:2,w:180,h:50},{id:3,w:180,h:50},"
            + "{id:4,t:input,w:180,h:50,v:abc}]}", () -> {
            ViewGroup parent = (ViewGroup) view.findViewWithTag(1);
            EditText field = (EditText) view.findViewWithTag(4);
            field.requestFocus();
            field.setSelection(1, 2);
            // ABC -> CBA. Zero indices are omitted by the Go encoder.
            show("[{op:m,id:4,pid:1},{op:m,id:3,pid:1,idx:1}]", () -> {
                expectOrder(parent, 4, 3, 2);
                // Move out of the middle, remove a sibling and insert at index 1.
                show("[{op:m,id:3,pid:1,idx:2},{op:r,id:3,pid:1},"
                    + "{op:c,id:5,pid:1,idx:1,n:{id:5,w:180,h:50}}]", () -> {
                    expectOrder(parent, 4, 5, 2);
                    show("[{op:c,id:6,pid:1,n:{id:6,w:180,h:50}},"
                        + "{op:m,id:4,pid:1,idx:2}]", () -> {
                        expectOrder(parent, 6, 5, 4, 2);
                        if (view.findViewWithTag(4) != field || !field.hasFocus()
                                || field.getSelectionStart() != 1 || field.getSelectionEnd() != 2)
                            events += "moved-caret ";
                        testVirtualOrder();
                    });
                });
            });
        });
    }

    private void testVirtualOrder() {
        show(list(""), () -> {
            ScrollView sv = (ScrollView) view.findViewWithTag(9);
            ViewGroup box = (ViewGroup) sv.getChildAt(0);
            View row = view.findViewWithTag(12);
            show("[{op:m,id:12,pid:9},{op:r,id:11,pid:9},"
                + "{op:c,id:300,pid:9,idx:1,n:{id:300,w:180,h:40,y:40}}]", () -> {
                expectOrder(box, 12, 300, 10, 13);
                if (view.findViewWithTag(12) != row) events += "remounted-row ";
                sv.scrollTo(0, dp(960));
                view.postDelayed(() -> {
                    if (view.findViewWithTag(12) != null) events += "offscreen-mounted ";
                    show("[{op:m,id:10,pid:9},{op:c,id:301,pid:12,n:{id:301,w:40,h:40}},"
                        + "{op:c,id:302,pid:12,n:{id:302,w:40,h:40}},"
                        + "{op:m,id:301,pid:12}]", () -> {
                        sv.scrollTo(0, 0);
                        view.postDelayed(() -> {
                            expectOrder(box, 10, 12, 300, 13);
                            ViewGroup nested = (ViewGroup) view.findViewWithTag(12);
                            if (nested != null) expectOrder(nested, 301, 302);
                            else events += "missing-row ";
                            testPoolLimit();
                        }, 100);
                    });
                }, 100);
            });
        });
    }

    private void testPoolLimit() {
        // A jump completely replaces a window of more than 32 keyed controls.
        StringBuilder rows = new StringBuilder();
        for (int i = 0; i < 120; i++) {
            if (i > 0) rows.append(',');
            rows.append("{id:").append(100+i).append(",k:key").append(i)
                .append(",t:label,w:120,h:8,y:").append(8*i).append("}");
        }
        show("{id:9,sy:true,w:180,h:160,ch:[" + rows + "]}", () -> {
            ScrollView sv = (ScrollView) view.findViewWithTag(9);
            ViewGroup box = (ViewGroup) sv.getChildAt(0);
            java.util.HashSet<View> old = new java.util.HashSet<>();
            for (int i = 0; i < box.getChildCount(); i++) old.add(box.getChildAt(i));
            sv.scrollTo(0, dp(800));
            int reused = 0;
            for (int i = 0; i < box.getChildCount(); i++) {
                if (old.contains(box.getChildAt(i))) reused++;
            }
            if (old.size() <= 32 || reused != 32) events += "pool-limit/" + reused + " ";
            testKeyedRows();
        });
    }

    private String keyedRow(int i, int y) {
        return "{id:" + (100+i) + ",k:row" + i + ",w:180,h:40,y:" + y;
    }

    private void testKeyedRows() {
        StringBuilder rows = new StringBuilder();
        for (int i = 0; i < 40; i++) {
            if (i > 0) rows.append(',');
            boolean old = i < 10;
            rows.append(keyedRow(i, 40*i))
                .append(old ? ",bg:42,ev:{click:stale}" : "")
                .append(",ch:[{id:").append(200+i).append(",t:label,w:60,h:40,tx:text").append(i)
                .append(old ? ",tr:true,bg:42,dis:true,ev:{click:stale}" : "")
                .append("},{id:").append(300+i).append(",t:button,x:60,w:60,h:40,v:v").append(i)
                .append(old ? ",ev:{contextmenu:stale,click:stale}" : ",ev:{click:fresh}")
                .append("},{id:").append(400+i).append(",t:checkbox,x:120,w:60,h:40,ck:").append(old)
                .append(",ev:{toggle:toggle").append(i).append("}}]}");
        }
        show("{id:9,sy:true,w:180,h:120,ch:[" + rows + "]}", () -> {
            ScrollView sv = (ScrollView) view.findViewWithTag(9);
            java.util.HashSet<View> old = new java.util.HashSet<>();
            for (int id = 100; id <= 400; id += 100) {
                for (int i = 0; i < 8; i++) old.add(view.findViewWithTag(id+i));
            }
            sv.scrollTo(0, dp(800) + 7);
            view.postDelayed(() -> {
                View row = view.findViewWithTag(120);
                TextView label = view.findViewWithTag(220);
                View button = view.findViewWithTag(320);
                CheckBox check = view.findViewWithTag(420);
                if (!old.contains(row) || !old.contains(label) || !old.contains(button)
                        || old.contains(check) || check.isChecked()) events += "wrong-reuse ";
                if (row.isClickable() || row.getBackground() != null || label.isClickable()
                        || label.getAlpha() != 1f || label.getBackground() != null
                        || label.getEllipsize() != null || !"text20".contentEquals(label.getText())
                        || button.isLongClickable()) events += "stale-state ";
                button.performClick();
                check.performClick();
                testAnchor(sv, row, 20, 7);
            }, 100);
        });
    }

    private String shiftRows(boolean prepend) {
        StringBuilder patch = new StringBuilder(prepend
            ? "[{op:c,pid:9,id:99,n:{id:99,k:prefix,w:180,h:73}}"
            : "[{op:r,pid:9,id:99}");
        for (int i = 0; i < 40; i++) {
            patch.append(",{op:u,pid:9,id:").append(100+i).append(",n:")
                .append(keyedRow(i, 40*i + (prepend ? 73 : 0))).append("}}");
        }
        return patch.append("]").toString();
    }

    private void testAnchor(ScrollView sv, View row, int i, int inset) {
        show(shiftRows(true), () -> {
            if (view.findViewWithTag(100+i) != row || row.getTop() - sv.getScrollY() != -inset)
                events += "prepend/" + sv.getScrollY() + " ";
            show(shiftRows(false), () -> {
                if (view.findViewWithTag(100+i) != row || row.getTop() - sv.getScrollY() != -inset)
                    events += "delete/" + sv.getScrollY() + " ";
                if (i == 20) {
                    // The next prepend will move the anchor beyond the old scroll range.
                    sv.scrollTo(0, dp(1480));
                    view.postDelayed(() -> testAnchor(sv, view.findViewWithTag(137), 37, 0), 100);
                } else {
                    checkResults();
                }
            });
        });
    }

    private void checkResults() {
        String expected = "hold/A tap/A open/B changed/C pick/p dialog/d edit/ab accept/ab "
            + "move/140 latest/600 restored/0 first/ added/ last/ more/ horizontal/110 horizontal/140 horizontal/120 vertical/4 vertical/0 "
            + "hover/card\nready hover/card\n hover/card\ndone hover/card\n "
            + "hover/card\nready moveCard/card\nready hover/card\ncard moveCard/card\ncard "
            + "hover/card\ndone hover/card\n hover/card\nready hover/card\n "
            + "hover/card\nready hover/card\n moveCard/new\nready "
            + "newInput/x newSubmit/x note/draft on/ color/blue fresh/v20 toggle20/ ";
        Log.i("OverlayCheck", expected.equals(events)
            ? "PASS long press, rebind, overlay hit tests, picker, editor, scroll, drag, drop, canvas, virtual patches, form events, frame recovery, sibling order, keyed pool, scroll anchor" : "FAIL " + events.replace("\n", "|"));
        finish();
    }
}
