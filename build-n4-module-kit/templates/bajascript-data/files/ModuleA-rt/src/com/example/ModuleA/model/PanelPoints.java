/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.regex.Pattern;

/**
 * PanelPoints — the list of points a panel shows, zero-Baja so a plain JUnit test runs it without a station.
 *
 * <p>An integrator writes the points into the panel's {@code points} slot, one slot ORD per line (commas work too). The
 * page asks the station for the list instead of parsing the slot itself, so the rule lives in one place: only a slot ORD of
 * the station passes (no pipe after the slot path, so no BQL, no view, no other scheme), at most {@link #MAX_POINTS} of
 * at most {@link #MAX_ORD_LENGTH} characters. What does not pass is counted, never kept.</p>
 */
public final class PanelPoints
{
  /** Points per panel: one batch resolve and one Subscriber hold at most this many components. */
  public static final int MAX_POINTS = 50;
  public static final int MAX_ORD_LENGTH = 300;

  /** Every accepted ORD starts here: a slot ORD of this station. */
  private static final String BASE = "station:|slot:/";
  /** What follows the base: names (slot-path escapes allowed) joined by one slash. */
  private static final Pattern PATH = Pattern.compile("[A-Za-z0-9_$.\\-]+(/[A-Za-z0-9_$.\\-]+)*");

  private PanelPoints() {}

  /** The valid ORDs in order, each once, and how many entries were refused (invalid, or over the cap). */
  public static final class Parsed
  {
    public final List<String> ords;
    public final int rejected;

    Parsed(List<String> ords, int rejected)
    {
      this.ords = Collections.unmodifiableList(ords);
      this.rejected = rejected;
    }
  }

  public static Parsed parse(String text)
  {
    Set<String> ords = new LinkedHashSet<String>();
    int rejected = 0;
    if (text != null)
      for (String entry : text.split("[\\r\\n,]+"))
      {
        String ord = entry.trim();
        if (ord.isEmpty() || ords.contains(ord)) continue;
        if (valid(ord) && ords.size() < MAX_POINTS) ords.add(ord);
        else rejected++;
      }
    return new Parsed(new ArrayList<String>(ords), rejected);
  }

  private static boolean valid(String ord)
  {
    if (ord.length() > MAX_ORD_LENGTH || !ord.startsWith(BASE)) return false;
    String path = ord.substring(BASE.length());
    if (!PATH.matcher(path).matches()) return false;
    for (String part : path.split("/"))
      if (part.equals(".") || part.equals("..")) return false;
    return true;
  }

  /** The reply of the point-list call, a Map the station turns into JSON: {@code ok}, {@code count}, {@code rejected}, {@code ords}. */
  public static Map<String, Object> reply(Parsed p)
  {
    Map<String, Object> reply = new LinkedHashMap<String, Object>();
    reply.put("ok", Boolean.TRUE);
    reply.put("count", Integer.valueOf(p.ords.size()));
    reply.put("rejected", Integer.valueOf(p.rejected));
    reply.put("ords", new ArrayList<String>(p.ords));
    return reply;
  }
}
