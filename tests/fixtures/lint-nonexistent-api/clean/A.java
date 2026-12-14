class A extends BNDevice {
    void f(Runnable r) {
        postAsync(r);
        getNetwork().postAsync(r);
        new BRunnableJob(() -> go()).submit(cx);
    }
}
