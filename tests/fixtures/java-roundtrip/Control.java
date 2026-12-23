package sample;

public final class Control {
    private static final int[] SCALE = {0, 5, 10, 25};

    public static int apply(int x, int mode) {
        int total = 0;
        for (int i = 0; i < 4; i++) {
            if (x < i) continue;
            total += SCALE[i];
        }
        switch (mode) {
            case 0: return x + total;
            case 1: return Math.max(-50, Math.min(50, x));
            case 2:
                try { return 200 / x; }
                catch (ArithmeticException ex) { return -999; }
            default: return x > 10 ? 1 : 0;
        }
    }

    public static boolean latch(int x, boolean prior) {
        return x > 12 || (prior && x >= 4);
    }
}
