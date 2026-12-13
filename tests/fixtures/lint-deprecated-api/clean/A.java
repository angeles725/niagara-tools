package com.acme.mod;

import java.util.ArrayList;
import java.util.List;

public class A {
  private final List<String> names = new ArrayList<>();

  void f(Object o) {
    names.add("a");
    names.add(0, "b");
    o.toString();
    other.add("x", y);
  }
}
