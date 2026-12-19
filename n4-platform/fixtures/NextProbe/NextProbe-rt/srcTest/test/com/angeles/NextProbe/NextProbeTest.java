package test.com.angeles.NextProbe;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;

/** Check the detached run's public result without echoing installation logs. */
public final class NextProbeTest
{
  public static void main(String[] args) throws Exception
  {
    int matches = 0;
    try (BufferedReader output = new BufferedReader(new InputStreamReader(
        System.in, StandardCharsets.UTF_8)))
    {
      String line;
      while ((line = output.readLine()) != null)
        if (line.trim().matches("(?:.*\\s)?NextProbe PASS: 0 C -> 32 F; 100 C -> 212 F"))
          matches++;
    }
    if (matches != 1)
      throw new AssertionError("Expected one successful conversion check, got " + matches);
  }
}
