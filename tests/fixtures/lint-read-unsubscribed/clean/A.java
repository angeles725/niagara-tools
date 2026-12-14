class A extends BNProxyExt {
    public void readUnsubscribed(Context cx) {
        getNetwork().getPollScheduler().unsubscribe(this);
    }
}
