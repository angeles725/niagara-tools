package com.x;
class A {
  // System.gc();
  /* Runtime.getRuntime().gc(); */
  /** Never call System.gc() here. */
  String s = "System.gc()";
  String t = """
      Runtime.gc();
      """;
  void f() { MySystem.gc(); System.gcCount(); }
}
