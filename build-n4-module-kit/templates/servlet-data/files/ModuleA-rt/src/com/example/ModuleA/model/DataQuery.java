/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.regex.Pattern;

/**
 * DataQuery — what the servlet accepts in a request, zero-Baja so a plain JUnit test runs it without a station.
 *
 * <p>The query is a bounded list of {@code path} parameters, each a path below the servlet's scope. Nothing here trusts
 * the count or the content: a path has no scheme, no pipe, no dot segment and no leading slash, so a caller never
 * names an absolute ORD. A refusal is an {@link IllegalArgumentException} whose message never repeats the input.</p>
 */
public final class DataQuery
{
  /** Paths per request: a caller with more sends several requests. */
  public static final int MAX_PATHS = 50;
  public static final int MAX_PATH_LENGTH = 200;

  /** A path below the scope: names (slot-path escapes allowed) joined by one slash. */
  private static final Pattern PATH = Pattern.compile("[A-Za-z0-9_$.\\-]+(/[A-Za-z0-9_$.\\-]+)*");

  private DataQuery() {}

  /** The paths of a request, in order: 1 to {@link #MAX_PATHS} valid paths, or a refusal. */
  public static List<String> paths(String[] raw)
  {
    if (raw == null || raw.length == 0) throw new IllegalArgumentException("a path parameter is needed");
    if (raw.length > MAX_PATHS) throw new IllegalArgumentException("too many paths (" + raw.length + ", at most " + MAX_PATHS + ")");
    List<String> out = new ArrayList<String>(raw.length);
    for (String p : raw) out.add(path(p));
    return Collections.unmodifiableList(out);
  }

  /** One path below the scope. */
  public static String path(String s)
  {
    if (s == null || s.isEmpty() || s.length() > MAX_PATH_LENGTH)
      throw new IllegalArgumentException("a path must be 1 to " + MAX_PATH_LENGTH + " characters");
    if (!PATH.matcher(s).matches()) throw new IllegalArgumentException("a path has a character or a shape that is not allowed");
    for (String part : s.split("/"))
      if (part.equals(".") || part.equals("..")) throw new IllegalArgumentException("a path may not hold a dot segment");
    return s;
  }

  /** The ORD string of a path: the configured scope (a slot ORD of the one subtree the servlet serves) plus the path. */
  public static String ord(String scope, String path)
  {
    if (scope == null || scope.trim().isEmpty()) throw new IllegalStateException("the servlet's scope slot is not set");
    return scope.endsWith("/") ? scope + path : scope + "/" + path;
  }
}
