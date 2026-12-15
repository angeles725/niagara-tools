/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * RpcReply — the replies of the endpoint, zero-Baja. The station turns a returned {@code Map} into a JSON object
 * (NiagaraRpcUtil.convertFromCollection), so a reply holds only strings, booleans, finite numbers and nested maps; a
 * number JSON cannot carry (NaN, infinity) becomes an error row, never a thrown JSON error that fails the whole batch.
 */
public final class RpcReply
{
  private RpcReply() {}

  /** {@code {"ok":true,"value":v}}, or {@code bad-value} when v is not finite. */
  public static Map<String, Object> value(double v)
  {
    if (Double.isNaN(v) || Double.isInfinite(v)) return error("bad-value");
    Map<String, Object> row = new LinkedHashMap<String, Object>();
    row.put("ok", Boolean.TRUE);
    row.put("value", Double.valueOf(v));
    return row;
  }

  /** {@code {"ok":false,"error":code}}. */
  public static Map<String, Object> error(String code)
  {
    Map<String, Object> row = new LinkedHashMap<String, Object>();
    row.put("ok", Boolean.FALSE);
    row.put("error", code);
    return row;
  }

  /** The reply of a read call: one row per path, in the order asked, and the count. */
  public static Map<String, Object> batch(Map<String, Map<String, Object>> rows)
  {
    Map<String, Object> reply = new LinkedHashMap<String, Object>();
    reply.put("ok", Boolean.TRUE);
    reply.put("count", Integer.valueOf(rows.size()));
    reply.put("points", new LinkedHashMap<String, Object>(rows));
    return reply;
  }

  /** The reply of a write call: what was written. */
  public static Map<String, Object> written(String path, String slot, double v)
  {
    Map<String, Object> reply = value(v);
    reply.put("path", path);
    reply.put("slot", slot);
    return reply;
  }
}
