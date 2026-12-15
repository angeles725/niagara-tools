/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package test.com.example.ModuleA;

import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BComponent;
import javax.baja.sys.BDouble;
import javax.baja.sys.BLink;
import javax.baja.sys.Flags;
import javax.baja.util.BWsAnnotation;

import org.testng.Assert;
import org.testng.annotations.Test;

import com.angeles.wsplacement.BajaWsSheet;
import com.example.kitCommon.model.WsGrid;
import com.angeles.wsplacement.WsRelayout;
import com.angeles.wsplacement.WsRelayoutRun;

/**
 * BWsRelayoutLinkTest — a relayout of real nodes keeps their links (issue #1353). A pure test holds no link, so this one runs
 * in a test station: three module nodes stacked on Workbench's default stagger (as an older sync left them) and a link into the first,
 * one {@link BajaWsSheet#relayout} that moves them, then the same component, handle and link, a link that still carries a
 * source change, no overlap, and a second run that moves 0.
 *
 * <p>Copy it to {@code srcTest/test/<your package>/}, register it in {@code moduleTest-include.xml} (types/moduleTest.md,
 * templates/station-test/) and rename the package of {@code com.angeles.wsplacement} to the module's. It extends the
 * station-test template's base class.</p>
 */
@NiagaraType
@Test(groups = { "ModuleA" })
public class BWsRelayoutLinkTest
  extends BModuleAStationTestBase
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  @Test
  public void aRelayoutKeepsTheComponentItsHandleAndItsLinks()
    throws InterruptedException
  {
    BComponent sheet = mount("sheet", new BComponent());
    BComponent source = node(sheet, "source", "out", 0);
    BComponent target = node(sheet, "target", "in", 1);
    node(sheet, "other", "in", 2);
    BLink link = target.makeLink(source, source.getSlot("out"), target.getSlot("in"), null);
    target.add(null, link);
    Object handle = target.getHandle();
    int links = target.getLinks().length;

    WsRelayoutRun.Result first = BajaWsSheet.relayout(sheet, c -> true, WsGrid.standard());

    Assert.assertEquals(first.failed, 0, "a move failed: see the station log, logger ws-relayout");
    Assert.assertTrue(first.moved > 0, "nothing moved: the nodes sat on the default stagger");
    Assert.assertSame(sheet.get("target"), target, "the relayout replaced the node instead of setting its annotation");
    Assert.assertEquals(target.getHandle(), handle, "the node's handle changed");
    Assert.assertEquals(target.getLinks().length, links, "the node lost a link");
    Assert.assertTrue(link.getParent() == target && link.getSourceComponent() == source, "the link no longer joins source and target");
    double sent = 42.5d;
    source.set("out", BDouble.make(sent));
    Assert.assertTrue(await(() -> ((BDouble)target.get("in")).getDouble() == sent, 5_000L),
      "the link no longer carries a source change to the moved node");

    Assert.assertFalse(WsRelayout.overlapping(new BajaWsSheet(sheet, c -> true).blocks()), "two nodes still overlap");
    for (BComponent c : sheet.getChildComponents())
      Assert.assertTrue(c.get(BWsAnnotation.PROPERTY_NAME) instanceof BWsAnnotation, c.getName() + " has no wsAnnotation");
    Assert.assertEquals(BajaWsSheet.relayout(sheet, c -> true, WsGrid.standard()).moved, 0, "the second run moved a node");
  }

  /** Child {@code k} of {@code sheet}, on Workbench's default stagger cell, with one double slot so a link can join two. */
  private static BComponent node(BComponent sheet, String name, String slot, int k)
  {
    BComponent c = new BComponent();
    c.add(slot, BDouble.make(0d));
    c.add(BWsAnnotation.PROPERTY_NAME, BWsAnnotation.make(6 + 4 * k, 6 + 4 * k, 8), Flags.READONLY);
    sheet.add(name, c);
    return c;
  }
}
