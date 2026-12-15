/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import java.util.regex.Pattern;

/**
 * RpcPayload — what the endpoint accepts from a caller, zero-Baja so a plain JUnit test runs it without a station.
 *
 * <p>The station gives an RPC method the caller's JSON as {@code List}, {@code Map}, {@code String}, {@code Boolean}
 * or a number (NiagaraRpcUtil.convertToCollection); nothing here trusts its type, its size or its content. The bounds
 * are constants: a count, a length per path and a magnitude, so one call cannot ask for unbounded work. A refusal
 * is an {@link IllegalArgumentException} with a message that never repeats the input.</p>
 */
public final class RpcPayload
{
  /** Paths per read call: a caller with more sends several calls (rpcShape.js chunks at this size). */
  public static final int MAX_PATHS = 50;
  public static final int MAX_PATH_LENGTH = 200;
  public static final int MAX_SLOT_LENGTH = 64;
  /** A written value is a finite number of at most this size in either direction. */
  public static final double MAX_ABS_VALUE = 1.0e9;

  /** A path below the endpoint's scope: names (slot-path escapes allowed) joined by one slash, no scheme, no pipe. */
  private static final Pattern PATH = Pattern.compile("[A-Za-z0-9_$.\\-]+(/[A-Za-z0-9_$.\\-]+)*");
  private static final Pattern SLOT = Pattern.compile("[A-Za-z][A-Za-z0-9_$]*");

  private RpcPayload() {}

  /** The paths of a read call, in order; a list of 1 to {@link #MAX_PATHS} valid paths, or a refusal. */
  public static List<String> paths(Object raw)
  {
    if (!(raw instanceof List)) throw bad("paths must be a list");
    List<?> list = (List<?>) raw;
    if (list.isEmpty()) throw bad("paths is empty");
    if (list.size() > MAX_PATHS) throw bad("too many paths (" + list.size() + ", at most " + MAX_PATHS + ")");
    List<String> out = new ArrayList<String>(list.size());
    for (Object item : list) out.add(path(item));
    return Collections.unmodifiableList(out);
  }

  /** One path below the scope: no leading slash, no empty or dot segment, no scheme, no pipe, no white space. */
  public static String path(Object raw)
  {
    if (!(raw instanceof String)) throw bad("a path must be a string");
    String s = (String) raw;
    if (s.isEmpty() || s.length() > MAX_PATH_LENGTH) throw bad("a path must be 1 to " + MAX_PATH_LENGTH + " characters");
    if (!PATH.matcher(s).matches()) throw bad("a path has a character or a shape that is not allowed");
    for (String part : s.split("/"))
      if (part.equals(".") || part.equals("..")) throw bad("a path may not hold a dot segment");
    return s;
  }

  /** The request of a write call: the path, the slot and one bounded number. */
  public static WriteRequest write(Object raw)
  {
    if (!(raw instanceof Map)) throw bad("the write request must be an object");
    Map<?, ?> m = (Map<?, ?>) raw;
    String path = path(m.get("path"));
    Object slot = m.get("slot");
    if (!(slot instanceof String) || ((String) slot).length() > MAX_SLOT_LENGTH || !SLOT.matcher((String) slot).matches())
      throw bad("the slot must be a name of 1 to " + MAX_SLOT_LENGTH + " characters");
    Object value = m.get("value");
    if (!(value instanceof Number)) throw bad("the value must be a number");
    double v = ((Number) value).doubleValue();
    if (Double.isNaN(v) || Double.isInfinite(v) || Math.abs(v) > MAX_ABS_VALUE)
      throw bad("the value must be a finite number of at most " + MAX_ABS_VALUE);
    return new WriteRequest(path, (String) slot, v);
  }

  /** The ORD string of a path: the configured scope (a slot ORD of the one subtree the endpoint serves) plus the path. */
  public static String ord(String scope, String path)
  {
    if (scope == null || scope.trim().isEmpty()) throw new IllegalStateException("the endpoint's scope slot is not set");
    return scope.endsWith("/") ? scope + path : scope + "/" + path;
  }

  private static IllegalArgumentException bad(String why)
  {
    return new IllegalArgumentException(why);
  }

  /** A parsed, bounded write call. */
  public static final class WriteRequest
  {
    public final String path;
    public final String slot;
    public final double value;

    WriteRequest(String path, String slot, double value)
    {
      this.path = path;
      this.slot = slot;
      this.value = value;
    }
  }
}
