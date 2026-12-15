@NiagaraAction(name = "run", flags = Flags.ASYNC)
@NiagaraAction(name = "sync")
public class A extends BComponent {
  public void doRun(Context cx) {
    cx.getUser().getName();
  }
  public void doSync(Context cx) {
    cx.getUser().getName();
  }
}
