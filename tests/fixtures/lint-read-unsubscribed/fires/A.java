class A extends BNProxyExt {
    public void readUnsubscribed(Context cx) {
        getNetwork().send(buildPollRequest());
    }
}
