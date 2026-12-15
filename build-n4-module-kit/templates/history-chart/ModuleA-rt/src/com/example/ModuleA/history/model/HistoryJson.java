/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.history.model;

/** HistoryJson — the two answers of the endpoint as JSON text (zero-Baja; no JSON library is on the rt class path). */
public final class HistoryJson
{
  private HistoryJson() {}

  /** One object: the request's echo, how the read was made, and the points as parallel arrays {@code t}, {@code v}. */
  public static String series(String id, String range, long fromMillis, long toMillis, SeriesBuilder.Series s)
  {
    StringBuilder sb = new StringBuilder(64 + s.times.length * 24);
    sb.append("{\"id\":");
    quote(sb, id);
    sb.append(",\"range\":");
    quote(sb, range);
    sb.append(",\"from\":").append(fromMillis).append(",\"to\":").append(toMillis);
    sb.append(",\"rollupMs\":").append(s.rollupMs).append(",\"records\":").append(s.records);
    sb.append(",\"skipped\":").append(s.skipped).append(",\"truncated\":").append(s.truncated);
    sb.append(",\"t\":[");
    for (int i = 0; i < s.times.length; i++) sb.append(i == 0 ? "" : ",").append(s.times[i]);
    sb.append("],\"v\":[");
    for (int i = 0; i < s.values.length; i++) sb.append(i == 0 ? "" : ",").append(s.values[i]);
    return sb.append("]}").toString();
  }

  /** {@code {"error":"<text>"}}: what a client shows; never a stack trace or a station path. */
  public static String error(String text)
  {
    StringBuilder sb = new StringBuilder("{\"error\":");
    quote(sb, text);
    return sb.append('}').toString();
  }

  private static void quote(StringBuilder sb, String s)
  {
    sb.append('"');
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      if (c == '"' || c == '\\') sb.append('\\').append(c);
      else if (c == '\n') sb.append("\\n");
      else if (c == '\r') sb.append("\\r");
      else if (c == '\t') sb.append("\\t");
      else if (c < 0x20) sb.append(String.format("\\u%04x", (int) c));
      else sb.append(c);
    }
    sb.append('"');
  }
}
