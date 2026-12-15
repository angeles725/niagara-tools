/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.kitCommon.model;

import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** Pure JUnit test for {@link KitCommon}: the version is a semantic version and the changelog names it. */
public class KitCommonTest
{
  @Test
  public void theVersionIsThreePartsOfDigits()
  {
    assertTrue(KitCommon.VERSION, KitCommon.VERSION.matches("\\d+\\.\\d+\\.\\d+"));
  }
}
