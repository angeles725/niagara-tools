/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.util.List;

/** DataReply — the JSON bodies of the servlet, zero-Baja. A body over {@link JsonOut#MAX_BYTES} is refused, never cut. */
public final class DataReply
{
  /** The status of a reply that would not fit the cap. */
  public static final int TOO_LARGE_STATUS = 413;

  private DataReply() {}

  /** One point of a read: its value, or why there is none. */
  public static final class Row
  {
    final String path;
    final boolean ok;
    final double value;
    final String error;

    private Row(String path, boolean ok, double value, String error)
    {
      this.path = path;
      this.ok = ok;
      this.value = value;
      this.error = error;
    }

    /** A value row; a number JSON cannot carry (NaN, infinity) is an error row. */
    public static Row value(String path, double v)
    {
      if (Double.isNaN(v) || Double.isInfinite(v)) return error(path, "bad-value");
      return new Row(path, true, v, null);
    }

    public static Row error(String path, String code)
    {
      return new Row(path, false, 0, code);
    }
  }

  /** {@code {"ok":true,"count":n,"points":[...]}}: a row per path in the order asked. */
  public static String points(List<Row> rows) throws JsonOut.TooLarge
  {
    JsonOut out = new JsonOut(JsonOut.MAX_BYTES);
    out.raw("{\"ok\":true,\"count\":" + rows.size() + ",\"points\":[");
    for (int i = 0; i < rows.size(); i++)
    {
      Row r = rows.get(i);
      out.raw(i == 0 ? "{\"path\":" : ",{\"path\":").string(r.path).raw(",\"ok\":" + r.ok);
      if (r.ok) out.raw(",\"value\":").number(r.value);
      else out.raw(",\"error\":").string(r.error);
      out.raw("}");
    }
    return out.raw("]}").toString();
  }

  /** {@code {"ok":false,"error":code}}. */
  public static String error(String code)
  {
    return "{\"ok\":false,\"error\":" + JsonOut.quote(code) + "}";
  }
}
