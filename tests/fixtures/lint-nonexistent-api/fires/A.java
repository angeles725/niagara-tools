class A extends BWorker {
    void f(Runnable r) {
        postAsync(r);
        BJobs.submit(job, cx);
    }
}
