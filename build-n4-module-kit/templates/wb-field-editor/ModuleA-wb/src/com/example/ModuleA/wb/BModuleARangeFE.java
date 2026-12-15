/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA.wb;

import javax.baja.nre.annotations.AgentOn;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.BDouble;
import javax.baja.sys.BObject;
import javax.baja.sys.BStruct;
import javax.baja.sys.Context;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;
import javax.baja.ui.BLabel;
import javax.baja.ui.pane.BGridPane;
import javax.baja.util.Lexicon;
import javax.baja.workbench.CannotSaveException;
import javax.baja.workbench.fieldeditor.BWbFieldEditor;

import com.example.ModuleA.model.RangeRule;

/**
 * BModuleARangeFE — the Workbench field editor for a {@code ModuleA:ModuleARange} value: a low and a high field, one
 * editor for the pair (types/wb-widgets.md § How much wb is enough, rung 1; § FieldEditor recipe).
 *
 * <p>The recipe: the constructor builds the widgets and wires their modified signal to {@code setModified}; the
 * three hooks load the value, save it and cascade read-only. The two number fields are the standard editors from
 * {@link BWbFieldEditor#makeFor(BObject)}, not text fields to parse. The view is a thin adapter: what makes a range
 * legal is {@link RangeRule}.</p>
 *
 * <p>The value is a struct, so the editor is edit-by-reference: {@code doSaveValue} writes the two slots back into
 * the instance {@code doLoadValue} was given and returns that same instance (a new one would be refused:
 * {@code BWbEditor.saveValue}). An illegal range is refused before any slot is written, so a refused save leaves the
 * value as it was. {@code @AgentOn} on the type is what registers the editor: the annotation processor writes the
 * {@code <agent>} entry of {@code module-include.xml}, and {@code requiredPermissions} would only hide the editor,
 * never protect the value.</p>
 */
@NiagaraType(agent = @AgentOn(types = { "ModuleA:ModuleARange" }))
public class BModuleARangeFE
  extends BWbFieldEditor
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  private final BWbFieldEditor low;
  private final BWbFieldEditor high;
  private BStruct range;   // the value being edited, kept by reference

  public BModuleARangeFE()
  {
    Lexicon lex = Lexicon.make(BModuleARangeFE.class);
    low = BWbFieldEditor.makeFor(BDouble.DEFAULT);
    high = BWbFieldEditor.makeFor(BDouble.DEFAULT);

    BGridPane grid = new BGridPane(2);
    grid.add(null, new BLabel(lex.getText("lowLabel")));
    grid.add(null, low);
    grid.add(null, new BLabel(lex.getText("highLabel")));
    grid.add(null, high);

    // an edit in either field marks this editor modified; a saveValue() of an unmodified editor returns the value as is
    linkTo(null, low, pluginModified, setModified);
    linkTo(null, high, pluginModified, setModified);
    setContent(grid);
  }

  @Override
  protected void doLoadValue(BObject value, Context cx)
  {
    range = (BStruct) value;
    low.loadValue(range.get("low"), cx);
    high.loadValue(range.get("high"), cx);
  }

  @Override
  protected BObject doSaveValue(BObject value, Context cx)
    throws Exception
  {
    BDouble newLow = (BDouble) low.saveValue();
    BDouble newHigh = (BDouble) high.saveValue();
    String refused = RangeRule.check(newLow.getDouble(), newHigh.getDouble());
    if (refused != null) throw new CannotSaveException(refused);
    range.set("low", newLow, cx);
    range.set("high", newHigh, cx);
    return range;
  }

  @Override
  protected void doSetReadonly(boolean readonly)
  {
    for (BWbFieldEditor editor : new BWbFieldEditor[] { low, high })
    {
      // null-context-ok: the read-only flag is this editor's own widget state, not a write to a station component
      editor.setReadonly(readonly);
    }
  }
}
