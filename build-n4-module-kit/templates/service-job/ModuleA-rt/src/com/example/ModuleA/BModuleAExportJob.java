/*
 * Copyright 2026 Example. All Rights Reserved.
 */
package com.example.ModuleA;

import java.io.BufferedWriter;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.OutputStream;
import java.io.OutputStreamWriter;
import java.io.Writer;
import java.nio.charset.StandardCharsets;

import javax.baja.file.BIFile;
import javax.baja.file.BFileSpace;
import javax.baja.file.BajaFileUtil;
import javax.baja.file.FilePath;
import javax.baja.job.BSimpleJob;
import javax.baja.job.JobCancelException;
import javax.baja.naming.BOrd;
import javax.baja.nre.annotations.NiagaraType;
import javax.baja.sys.Context;
import javax.baja.sys.Sys;
import javax.baja.sys.Type;

import com.example.ModuleA.model.ModuleAExport;

/**
 * BModuleAExportJob — streams the service's names to a station file, one line per name (types/logic-authoring.md
 * § Job contract). {@code run} executes on the job's own thread; the job bar shows its progress and log. The list is
 * capped at {@link ModuleAExport#MAX_NAMES} names (a longer one fails the job) and the log gets one line per
 * {@link ModuleAExport#LOG_EVERY} rows, never one per name. A file of that name that already exists is refused
 * unless the service's {@code overwrite} slot (admin) was true when the job was submitted. Only a {@code .csv} name is
 * written, one job at a time per file, and a job that fails or is cancelled removes its temporary file.
 */
@NiagaraType
public final class BModuleAExportJob
  extends BSimpleJob
{
  /*
   * Pre-slotomatic state: the AUTO region is absent. The build runs :slotomatic before :jar.
   */

  /** Type loading needs the public no-arg constructor. */
  public BModuleAExportJob() {}

  /** Copies the service's slots now: the job thread never reads them live, so an edit mid-run changes nothing. */
  public BModuleAExportJob(BModuleAService service)
  {
    this.fileName = service.getFileName();
    this.overwrite = service.getOverwrite();
    this.names = ModuleAExport.split(service.getPointNames());
  }

  @Override
  public void run(Context cx)
    throws Exception
  {
    if (!ModuleAExport.isPlainFileName(fileName))
      throw new IllegalArgumentException("fileName must be a plain .csv file name: " + fileName);
    ModuleAExport.requireWithinCap(names.length);   // before any file is touched: a refused list leaves the old export whole
    // A second export of this file fails here, before it can touch the running one's temp file.
    try (ModuleAExport.Claim claim = ModuleAExport.claim(fileName))
    {
      // cx is the submitter's Context: pass it to every set and invoke, so each write has a user and an audit record.
      // Power-safe write (types/logic.md § Atomic file replace): the rows go to <name>.tmp, which is synced to storage
      // and only then moved over <name>, so a power cut or a cancel leaves the previous export whole.
      BIFile tmp = BajaFileUtil.createFileToOverwrite(BOrd.make("file:^" + fileName + ".tmp"), cx);   // own temp
      String tmpPath = tmp.getFilePath().toString();
      String destPath = tmpPath.substring(0, tmpPath.length() - ".tmp".length());
      StationFiles files = new StationFiles(tmp.getFileSpace(), cx);
      claim.holds(tmpPath, files);   // a failure or a cancel below removes the temp file
      // The export itself is never created over: an existing file of that name is refused unless overwrite is set.
      try
      {
        ModuleAExport.requireMayWrite(fileName, files.exists(destPath), overwrite);
      }
      catch (IllegalStateException refused)
      {
        files.delete(tmpPath);   // no row was written: the existing export and the station stay as they were
        throw refused;
      }
      // Rows go straight to the file through a buffered writer: the output is never held in memory whole.
      try (OutputStream os = tmp.getOutputStream();
           Writer out = new BufferedWriter(new OutputStreamWriter(os, StandardCharsets.UTF_8)))
      {
        for (int i = 0; i < names.length; i++)
        {
          if (!isAlive()) throw new JobCancelException();   // cancel is cooperative: check on every pass
          out.write(ModuleAExport.line(names[i]));
          out.write('\n');
          if (ModuleAExport.logRow(i, names.length)) log().message((i + 1) + " of " + names.length + " rows");
          progress((int)((i + 1) * 100L / names.length));
        }
        out.flush();
        // A station file space hands out a FileOutputStream: force the bytes to storage before any rename.
        if (os instanceof FileOutputStream) ((FileOutputStream)os).getFD().sync();
      }
      ModuleAExport.replace(tmpPath, destPath, destPath + ".bak", files);
    }
  }

  /** The station file space as the pure {@link ModuleAExport.FileOps}: every call carries the submitter's Context. */
  private static final class StationFiles
    implements ModuleAExport.FileOps
  {
    StationFiles(BFileSpace space, Context cx)
    {
      this.space = space;
      this.cx = cx;
    }

    @Override
    public boolean exists(String path)
    {
      return space.findFile(new FilePath(path)) != null;
    }

    @Override
    public void delete(String path)
      throws IOException
    {
      space.delete(new FilePath(path), cx);
    }

    @Override
    public void move(String from, String to)
      throws IOException
    {
      space.move(new FilePath(from), new FilePath(to), cx);
    }

    private final BFileSpace space;
    private final Context cx;
  }

  private String fileName = "";
  private boolean overwrite = false;
  private String[] names = new String[0];
}
