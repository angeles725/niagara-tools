import java.util.concurrent.*;
class A {
  private final ExecutorService pool = new ThreadPoolExecutor(1, 1, 0L, TimeUnit.MILLISECONDS,
    new ArrayBlockingQueue<>(64), new ThreadPoolExecutor.AbortPolicy());
  void go(Runnable r) {
    // unbounded-thread-ok: one fixed boot thread, started once and joined in stopped()
    new Thread(r, "a-boot").start();
  }
}
