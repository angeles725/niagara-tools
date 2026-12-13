package com.x;

@NiagaraType
@NiagaraAction(name = "setA", parameterType = "BDouble")
@NiagaraAction(name = "setB", parameterType = "BDouble")
public class BWaived extends BComponent
{
  // setter-action-ok: a Fox client calls this one and no link may drive the property
  public void doSetA(BDouble v) { setA(v.getDouble()); }
  // setter-action-ok:
  public void doSetB(BDouble v) { setB(v.getDouble()); }
}
