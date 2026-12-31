package dev.tailnative.measurecheck;

import android.os.Bundle;
import android.util.Log;
import dev.tailnative.TailNativeView;

public final class TailNativeActivity extends TailNativeView.HostActivity implements TailNativeView.Bridge {
    static { System.loadLibrary("tailnative"); }
    private native boolean check(float width, float height, float wrapped);
    private native long bench(int count, boolean cached);

    protected TailNativeView.Bridge createBridge() { return this; }
    public String render(float w, float h, boolean dark) { return "{id:1,w:100,h:100}"; }
    public String event(String name, String value, boolean checked, float w, float h, boolean dark) {
        return "";
    }

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        float[] single = TailNativeView.measureText(this, "中文\0🙂 TailNative", 16, 700, true, 0);
        float[] lines = TailNativeView.measureText(this, "中文换行测试 TailNative Android", 14, 400, false, 96);
        if (!check(single[0], single[1], lines[1])) {
            throw new AssertionError("Go metrics or wrapped layout differ from StaticLayout");
        }
        int count = 2000;
        String[] labels = new String[count];
        for (int i = 0; i < count; i++) labels[i] = "TailNative 中文 " + i;
        bench(count, false);
        for (int round = 0; round < 5; round++) {
            long start = System.nanoTime();
            for (String label : labels) TailNativeView.measureText(this, label, 16, 400, false, 96);
            long direct = (System.nanoTime() - start) / count;
            Log.i("MeasureCheck", "ns/op java=" + direct + " goMiss=" + bench(count, false)
                    + " goHit=" + bench(count, true));
        }
        Log.i("MeasureCheck", "PASS");
        finish();
    }
}
