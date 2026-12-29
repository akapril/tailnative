package dev.tailnative.overlaycheck;

import android.app.Activity;
import android.os.Bundle;
import android.os.SystemClock;
import android.util.Log;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewConfiguration;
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
            Log.i("OverlayCheck", "hold/A tap/A open/B changed/C ".equals(events)
                ? "PASS long press, rebind, modal disable, four overlay hit tests" : "FAIL " + events);
            finish();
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
}
