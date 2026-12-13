package com.example.rpc;

// A reduced copy, in our own words, of the shape of the station's schedule editor RPC class (BScheduleRpc, schedule-ux):
// every method is `unrestricted` and carries the reviewed marker with its reason; the mutating `save` checks operator write in a private helper that resolves the source
// ORD and tests the caller's permissions on it, and its own body holds no set(, invoke(, typed setter or do<Action>( call.
// validateSchedule has no source ORD and checks nothing. The lint reports `unrestricted` on every method (the waived
// copy is BStockScheduleWaivedWaived); the shape is UX/com/tridium/schedule/ux/rpc/BScheduleRpc.java:54-196, :242-251.
public class BStockScheduleWaived extends BSingleton
{
  // lint-niagara-rpc: reviewed validates a schedule the caller sent and touches no station data
  @NiagaraRpc(permissions = "unrestricted", transports = { @Transport(type = TransportType.box) })
  public static void validateSchedule(String encoded, Context cx) throws Exception
  {
    ScheduleValidator.validate(unmarshal(encoded, cx), cx);
  }

  // lint-niagara-rpc: reviewed operator read is checked in getSourceComp before any read
  @NiagaraRpc(permissions = "unrestricted", transports = { @Transport(type = TransportType.box), @Transport(type = TransportType.fox) })
  public static List<String> getHighlightedDates(String sourceOrd, String encoded, Context cx) throws Exception
  {
    BComponent source = getSourceComp(sourceOrd, BPermissions.operatorRead, cx);
    return handlerOf(source).highlighted(source, unmarshal(encoded, cx), cx);
  }

  // lint-niagara-rpc: reviewed operator write is checked in getSourceComp before any write
  @NiagaraRpc(permissions = "unrestricted", transports = { @Transport(type = TransportType.box), @Transport(type = TransportType.fox) })
  public static void save(String sourceOrd, String encoded, Context cx) throws Exception
  {
    BComponent source = getSourceComp(sourceOrd, BPermissions.operatorWrite, cx);
    handlerOf(source).saveSnapshot(source, unmarshal(encoded, cx), cx);
  }

  private static BComponent getSourceComp(String ord, BPermissions required, Context cx)
  {
    BComponent c = (BComponent) BOrd.make(ord).get(cx);
    if (!BUser.check(c, required, cx)) throw new PermissionException(ord);
    return c;
  }
}
