/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import com.example.ModuleA.model.RpcAccess;
import com.example.ModuleA.model.RpcAccess.Verdict;
import com.example.ModuleA.model.RpcPayload;
import com.example.ModuleA.model.RpcReply;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import javax.baja.naming.BOrd;
import javax.baja.nre.annotations.NiagaraProperty;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.rpc.NiagaraRpc;
import javax.baja.rpc.Transport;
import javax.baja.rpc.TransportType;
import javax.baja.security.PermissionException;
import javax.baja.sys.BComponent;
import javax.baja.sys.BDouble;
import javax.baja.sys.BINumeric;
import javax.baja.sys.BObject;
import javax.baja.sys.Context;
import javax.baja.sys.Flags;
import javax.baja.sys.Property;

/**
 * BModuleAEndpoint — the module's RPC endpoint (drop it anywhere in the station; a browser reaches it with
 * {@code baja.rpc(<its ORD>, 'readPoints', paths)}, see {@code ModuleA-rt/src/rc/js/rpcClient.js}).
 *
 * <p>Two methods, split by what they may do. {@link #readPoints} only reads and asks the station for {@code r}
 * (operator read) on this component. {@link #writePoint} writes one slot and asks for {@code w}; it also checks operator
 * write on the TARGET it writes, which the annotation cannot know. Neither is {@code unrestricted}: the browser is never
 * the boundary. Both serve BOX, the wire {@code baja.rpc} rides, and web, the {@code /rpc} servlet; each method's last
 * parameter is the caller's {@link Context}, the station finds the method by its types.</p>
 *
 * <p>Every decision is in {@code model/}: {@link RpcPayload} bounds what comes in, {@link RpcAccess} decides who may do
 * what, {@link RpcReply} shapes what goes out. This class only reads the station's answers into those. Only the
 * subtree named by {@code scope} is reachable; an empty scope serves nothing.</p>
 */
@NiagaraType
// The one subtree the endpoint serves, as a slot ORD that ends in a slash, e.g. "station:|slot:/Drivers/". Empty
// (the default) serves nothing: a caller never names an absolute ORD.
@NiagaraProperty(
  name = "scope",
  type = "String",
  defaultValue = ""
)
public class BModuleAEndpoint
  extends BComponent
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. Run build.sh; it invokes :slotomatic before :jar.
   */

  public BModuleAEndpoint() {}

  /**
   * Read the numeric value of up to {@link RpcPayload#MAX_PATHS} points below the scope, in one call. A point the caller
   * cannot read, or that is not there, is an error row; the others are still answered.
   */
  @NiagaraRpc(
    permissions = "r",
    transports = { @Transport(type = TransportType.box), @Transport(type = TransportType.web) }
  )
  public Map<String, Object> readPoints(List<?> paths, Context cx)
  {
    boolean hasUser = cx != null && cx.getUser() != null;
    Map<String, Map<String, Object>> rows = new LinkedHashMap<String, Map<String, Object>>();
    for (String path : RpcPayload.paths(paths))
    {
      BObject target = find(path, cx);
      Verdict verdict = RpcAccess.read(hasUser, target != null, canRead(target, cx));
      if (verdict == Verdict.OK && target instanceof BINumeric) rows.put(path, RpcReply.value(((BINumeric) target).getNumeric()));
      else rows.put(path, RpcReply.error(verdict == Verdict.OK ? "not-numeric" : RpcAccess.code(verdict)));
    }
    return RpcReply.batch(rows);
  }

  /**
   * Write one number to one operator slot of one component below the scope, as the caller: the station's audit names
   * the user. A refusal is thrown, so the browser's promise rejects.
   */
  @NiagaraRpc(
    permissions = "w",
    transports = { @Transport(type = TransportType.box), @Transport(type = TransportType.web) }
  )
  public Map<String, Object> writePoint(Map<?, ?> request, Context cx)
  {
    RpcPayload.WriteRequest w = RpcPayload.write(request);
    BObject found = find(w.path, cx);
    BComponent target = found instanceof BComponent ? (BComponent) found : null;
    Property slot = target == null ? null : target.getProperty(w.slot);
    Verdict verdict = RpcAccess.write(cx != null && cx.getUser() != null, target != null, canRead(target, cx),
        target != null && target.getPermissions(cx).hasOperatorWrite(),
        slot != null && (target.getFlags(slot) & Flags.OPERATOR) != 0 && target.get(slot) instanceof BDouble);
    if (verdict != Verdict.OK)
    {
      if (RpcAccess.isPermissionRefusal(verdict)) throw new PermissionException(RpcAccess.code(verdict));
      throw new IllegalArgumentException(RpcAccess.code(verdict));
    }
    target.set(slot, BDouble.make(w.value), cx);
    return RpcReply.written(w.path, w.slot, w.value);
  }

  /** The component or value at {@code path} below the scope, resolved as the caller; null when there is none. */
  private BObject find(String path, Context cx)
  {
    String ord = RpcPayload.ord(getScope(), path);   // throws when the scope is not set: a fault of the setup, not a missing point
    try
    {
      // lint-arbitrary-ord: reviewed the path passed RpcPayload.path (no scheme, no pipe, no dot segment) and sits below the scope
      return BOrd.make(ord).get(this, cx);
    }
    catch (RuntimeException e)
    {
      return null;   // an unresolved ORD or a syntax fault: this path is not there
    }
  }

  /** True when the target is a component and the caller has operator read on IT (not on the endpoint, not on the user). */
  private static boolean canRead(BObject target, Context cx)
  {
    return target instanceof BComponent && ((BComponent) target).getPermissions(cx).hasOperatorRead();
  }
}
