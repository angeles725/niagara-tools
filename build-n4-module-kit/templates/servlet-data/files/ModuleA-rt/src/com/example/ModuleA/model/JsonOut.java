/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.model;

import java.nio.charset.StandardCharsets;

/**
 * JsonOut — a JSON text that stops at a size cap, zero-Baja. The cap counts UTF-8 bytes, the size the response has on the
 * wire; a piece that would go over it is refused and not kept, so the text is never a truncated, invalid document.
 */
public final class JsonOut
{
  /** The largest response body the servlet writes, in bytes. */
  public static final int MAX_BYTES = 65536;
  public static final String CONTENT_TYPE = "application/json;charset=UTF-8";

  /** The body would pass the cap. */
  public static final class TooLarge extends Exception
  {
    private static final long serialVersionUID = 1L;

    TooLarge()
    {
      super("response over the size cap");
    }
  }

  private final StringBuilder out = new StringBuilder();
  private final int limit;
  private int bytes;

  public JsonOut(int limitBytes)
  {
    this.limit = limitBytes;
  }

  /** Append already valid JSON text. */
  public JsonOut raw(String piece) throws TooLarge
  {
    int n = piece.getBytes(StandardCharsets.UTF_8).length;
    if (bytes + n > limit) throw new TooLarge();
    out.append(piece);
    bytes += n;
    return this;
  }

  /** Append a JSON string, escaped. */
  public JsonOut string(String s) throws TooLarge
  {
    return raw(quote(s));
  }

  /** Append a JSON number; one JSON cannot carry (NaN, infinity) is null. */
  public JsonOut number(double v) throws TooLarge
  {
    return raw(Double.isNaN(v) || Double.isInfinite(v) ? "null" : Double.toString(v));
  }

  @Override
  public String toString()
  {
    return out.toString();
  }

  /**
   * A JSON string literal. Quote, backslash and control characters are escaped, and so are {@code < > &} and the two line
   * separators JavaScript treats as a line end, so the text is safe inside a script or an HTML attribute as well.
   */
  public static String quote(String s)
  {
    if (s == null) return "null";
    StringBuilder b = new StringBuilder(s.length() + 2).append('"');
    for (int i = 0; i < s.length(); i++)
    {
      char c = s.charAt(i);
      if (c == '"') b.append("\\\"");
      else if (c == '\\') b.append("\\\\");
      else if (c < 0x20 || c == '<' || c == '>' || c == '&' || c == '\u2028' || c == '\u2029') b.append(String.format("\\u%04x", (int) c));
      else b.append(c);
    }
    return b.append('"').toString();
  }
}
