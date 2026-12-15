package templatedrift

// exportFixes are the fixes of templates/service-job. Old shapes are the export before the cell and streaming
// fixes; current shapes are the hardened copy; shared shapes call kitCommon (issue #1572).
var exportFixes = []fix{
	{
		template: templateExport, id: "export-formula-safe-cells",
		missing: "export cells are formula-safe (a leading = + - @, tab or CR is neutralised)",
		locate:  pat("static String line ( String * )"),
		old:     []pattern{pat("static String line ( String * ) { return <chr> + * . replace (")},
		current: []pattern{pat("NUMBER . matcher (")},
		shared:  []pattern{pat("CsvCell . quote (")},
	},
	{
		template: templateExport, id: "export-streamed-rows",
		missing: "export rows stream through a writer, never held whole in memory",
		locate:  pat("createFileToOverwrite ("),
		old:     []pattern{pat("StringBuilder * = new StringBuilder (")},
		current: []pattern{pat("new BufferedWriter (")},
	},
	{
		template: templateExport, id: "export-log-every-nth-row",
		missing: "the job logs one message per N rows, not one per row",
		locate:  pat("createFileToOverwrite ("),
		old:     []pattern{pat("log ( ) . message ( * [ * ] )")},
		current: []pattern{pat("logRow (")},
	},
}
