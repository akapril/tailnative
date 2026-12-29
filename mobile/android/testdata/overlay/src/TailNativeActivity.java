package dev.tailnative.overlaycheck;

import android.app.Activity;
import android.os.Bundle;
import android.os.SystemClock;
import android.util.Log;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.inputmethod.EditorInfo;
import android.widget.EditText;
import dev.tailnative.TailNativeView;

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
        return "";
    }

    private void show(String json, Runnable check) {
        frame = json;
        view.render();
        view.postDelayed(check, 100);
    }

    private void touch(int action) {
        long now = SystemClock.uptimeMillis();
        if (action == MotionEvent.ACTION_DOWN) down = now;
        float xy = getResources().getDisplayMetrics().density * 30;
        MotionEvent ev = MotionEvent.obtain(down, now, action, xy, xy, 0);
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
                Log.i("OverlayCheck", "hold/A tap/A open/B changed/C pick/p dialog/d edit/ab accept/ab ".equals(events)
                    ? "PASS long press, rebind, modal disable, four overlay hit tests, picker, editor" : "FAIL " + events);
                finish();
            });
        });
    }
}
