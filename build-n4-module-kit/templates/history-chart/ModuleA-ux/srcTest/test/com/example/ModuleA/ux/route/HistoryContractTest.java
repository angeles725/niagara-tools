/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.ux.route;

import com.example.ModuleA.history.model.HistoryJson;
import com.example.ModuleA.history.model.RollupPlan;
import com.example.ModuleA.history.model.SeriesBuilder;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.junit.Test;
import static org.junit.Assert.*;

/**
 * The servlet side of the ux-rt API contract: every field {@code src/rc/js/contract.json} declares for
 * {@code GET /api/history} is in the JSON {@link HistoryJson#series} writes, with the type the contract names. The
 * consumer side is {@code srcTest/rc/spec/ModuleAChartSpec.js} over the same file. Pure JUnit, run from the -ux part
 * directory (toolbelt/run-pure-test.sh, module-map.sh tests).
 */
public class HistoryContractTest
{
  private static final Path CONTRACT = Paths.get("src", "rc", "js", "contract.json");

  @Test
  public void historyCarriesEveryContractField() throws Exception
  {
    SeriesBuilder b = new SeriesBuilder(RollupPlan.choose(1000L, 1, 1000), 1000, 10);
    b.add(1000L, 1.5);
    String body = HistoryJson.series("/S/h", "1h", 0L, 3_600_000L, b.finish());
    String json = new String(Files.readAllBytes(CONTRACT), StandardCharsets.UTF_8);
    Matcher fields = Pattern.compile(
        "\"GET /api/history\"\\s*:\\s*\\{\\s*\"fields\"\\s*:\\s*\\{([^}]*)\\}").matcher(json);
    assertTrue("route GET /api/history is not in " + CONTRACT, fields.find());
    Matcher f = Pattern.compile("\"(\\w+)\"\\s*:\\s*\"(\\w+)\"").matcher(fields.group(1));
    int n = 0;
    while (f.find()) {
      n++;
      String field = f.group(1);
      String type = f.group(2);
      assertTrue("field " + field + " of the contract is not in " + body, body.contains("\"" + field + "\":"));
      String start = "\"" + field + "\":";
      String value = body.substring(body.indexOf(start) + start.length());
      switch (type) {
        case "string": assertTrue(field + " is not a string in " + body, value.startsWith("\"")); break;
        case "array": assertTrue(field + " is not an array in " + body, value.startsWith("[")); break;
        case "boolean":
          assertTrue(field + " is not a boolean in " + body, value.startsWith("true") || value.startsWith("false"));
          break;
        case "number":
          assertTrue(field + " is not a number in " + body,
              Character.isDigit(value.charAt(0)) || value.charAt(0) == '-');
          break;
        default: fail("unknown contract type " + type + " for " + field);
      }
    }
    assertTrue("the contract declares no field", n > 0);
    int objects = body.split("\":", -1).length - 1;
    assertEquals("the body has a field the contract does not declare: " + body, n, objects);
  }
}
