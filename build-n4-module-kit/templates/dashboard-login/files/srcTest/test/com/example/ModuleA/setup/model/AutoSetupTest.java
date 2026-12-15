/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.setup.model;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import java.util.function.Function;
import org.junit.Test;

/** AutoSetup — the rules of what BModuleAService adds at station start when its autoSetup slot is true. */
public class AutoSetupTest
{
  @Test
  public void bothClassesWhenNoneExists()
  {
    assertEquals(Arrays.asList("ModuleA_Warning", "ModuleA_Alarm"),
        AutoSetup.classesToCreate(true, true, Collections.<String>emptyList()));
    assertEquals(AutoSetup.CLASSES, AutoSetup.classesToCreate(true, true, null));
  }

  @Test
  public void onlyTheMissingClass()
  {
    assertEquals(Collections.singletonList("ModuleA_Alarm"),
        AutoSetup.classesToCreate(true, true, Arrays.asList("defaultAlarmClass", "ModuleA_Warning")));
    assertTrue(AutoSetup.classesToCreate(true, true, AutoSetup.CLASSES).isEmpty());
  }

  @Test
  public void noClassesWhenOffOrNoAlarmService()
  {
    assertTrue(AutoSetup.classesToCreate(false, true, null).isEmpty());
    assertTrue(AutoSetup.classesToCreate(true, false, null).isEmpty());
    assertTrue(AutoSetup.classesToCreate(false, false, null).isEmpty());
  }

  @Test
  public void namesMatchCase()
  {
    // a class named in another case is another class for the alarm service: it is created
    assertEquals(AutoSetup.CLASSES,
        AutoSetup.classesToCreate(true, true, Arrays.asList("modulea_alarm", "MODULEA_WARNING")));
  }

  @Test
  public void servletOnlyWhenTheTypeIsKnownNoneExistsAndTheNameIsFree()
  {
    assertTrue(AutoSetup.addServlet(true, true, 0, false));
    assertFalse(AutoSetup.addServlet(false, true, 0, false));  // autoSetup off
    assertFalse(AutoSetup.addServlet(true, false, 0, false));  // the -ux jar is not installed
    assertFalse(AutoSetup.addServlet(true, true, 0, true));    // the slot name is taken
  }

  @Test
  public void neverWhenAServletExistsAnywhere()
  {
    // instances counts the whole component tree, one placed inside another component included
    assertFalse(AutoSetup.addServlet(true, true, 1, false));
    assertFalse(AutoSetup.addServlet(true, true, 2, false));
  }

  @Test
  public void servletSpecNamesTheUxModulesServlet()
  {
    assertEquals("ModuleA:ModuleAServlet", AutoSetup.SERVLET_TYPE);
    assertEquals("ModuleAServlet", AutoSetup.SERVLET_NAME);
  }

  @Test
  public void appendIndexIsTheNextFreeCell()
  {
    assertEquals(0, AutoSetup.appendIndex(0));
    assertEquals(4, AutoSetup.appendIndex(4));
    assertEquals(0, AutoSetup.appendIndex(-1));
  }

  /** A tree node that counts how often the walk reads its children. */
  private static final class Node
  {
    final String name;
    final List<Node> kids = new ArrayList<Node>();
    int visits;

    Node(String name, Node... below)
    {
      this.name = name;
      kids.addAll(Arrays.asList(below));
    }
  }

  private static final Function<Node, List<Node>> KIDS = new Function<Node, List<Node>>()
  {
    public List<Node> apply(Node n)
    {
      n.visits++;
      return n.kids;
    }
  };

  private static int visited(Node... nodes)
  {
    int n = 0;
    for (Node x : nodes) n += x.visits;
    return n;
  }

  @Test
  public void theTreeWalkStopsAtTheFirstMatchAndReadsNothingMore()
  {
    Node hit = new Node("servlet");
    Node later = new Node("later", new Node("deep"));
    Node first = new Node("first", hit);
    Node root = new Node("root", first, later);
    assertTrue(AutoSetup.anyInTree(root, KIDS, n -> n.name.equals("servlet")));
    // the nodes of the second branch are never read once the match is found
    assertEquals(0, later.visits);
    assertEquals(0, later.kids.get(0).visits);
    assertEquals(1, root.visits);
    assertEquals(1, first.visits);
  }

  @Test
  public void aTreeWithoutAMatchIsWalkedWhole()
  {
    Node a = new Node("a"), b = new Node("b", new Node("c")), root = new Node("root", a, b);
    assertFalse(AutoSetup.anyInTree(root, KIDS, n -> n.name.equals("servlet")));
    assertEquals(4, visited(root, a, b, b.kids.get(0)));   // each of the four nodes read once
  }

  @Test
  public void theRootCanMatchAndNothingMatchesNull()
  {
    Node root = new Node("servlet", new Node("x"));
    assertTrue(AutoSetup.anyInTree(root, KIDS, n -> true));
    assertEquals(0, root.kids.get(0).visits);
    assertFalse(AutoSetup.anyInTree((Node) null, KIDS, n -> true));
  }

  @Test
  public void aDeepTreeDoesNotOverflowTheStack()
  {
    Node root = new Node("root"), tail = root;
    for (int i = 0; i < 200000; i++)
    {
      Node next = new Node("n" + i);
      tail.kids.add(next);
      tail = next;
    }
    assertFalse(AutoSetup.anyInTree(root, KIDS, n -> false));
    assertTrue(AutoSetup.anyInTree(root, KIDS, n -> n.name.equals("n199999")));
  }
}
