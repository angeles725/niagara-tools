class A {
  void go(Runnable r) {
    new Thread(r, "a-worker").start();
  }
}
