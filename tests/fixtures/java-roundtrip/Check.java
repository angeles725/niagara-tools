public class Check {
    public static void main(String[] args) {
        for (int x = -128; x < 128; x++) {
            for (int mode = 0; mode < 4; mode++) {
                System.out.println(sample.Control.apply(x, mode) + ":"
                        + sample.Control.latch(x, mode % 2 == 0));
            }
        }
    }
}
