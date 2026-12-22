import com.sun.source.tree.*;
import com.sun.source.util.JavacTask;
import com.sun.source.util.TreeScanner;
import java.io.IOException;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.regex.Pattern;
import javax.lang.model.element.Modifier;
import javax.tools.*;

/** Offline syntax and marker comparison. Only the reporter runs, never its inputs. */
public class JavaQuality {
    static final String HELP = """
            Usage: java scripts/JavaQuality.java MANIFEST.tsv
            UTF-8 TSV: label, key, current.java, historical.java, [extra.java ...] (tabs, no header).
            Offline Java 8 syntax only; first clean whole file wins, otherwise unresolved.""";
    static final Pattern HARD = Pattern.compile("(?i)decompilation (?:failed|error)|failed to decompile|"
            + "could(?: not|n't) (?:be )?decompile|method not decompiled|while decompiling|"
            + "unable to decompile|JADX ERROR|\\*\\* GOTO|//\\s*Byte code:");
    static final Pattern FLOW = Pattern.compile("(?i)irreducible|control[ -]flow|unable to fully structure|"
            + "aggressive block sorting|possible behavio[u]?r change|JADX WARN");

    static String read(Path path) throws IOException {
        for (Path p = path.toAbsolutePath(); p != null; p = p.getParent()) {
            if (Files.isSymbolicLink(p)) throw invalid(path);
        }
        if (!Files.isRegularFile(path, LinkOption.NOFOLLOW_LINKS)) throw invalid(path);
        try (var in = Files.newInputStream(path, LinkOption.NOFOLLOW_LINKS)) {
            return StandardCharsets.UTF_8.newDecoder().decode(java.nio.ByteBuffer.wrap(in.readAllBytes())).toString();
        } catch (IOException e) {
            throw new IOException("cannot read UTF-8 file: " + path, e);
        }
    }

    static IOException invalid(Path path) {
        return new IOException("expected regular file without symlinks: " + path);
    }

    // Give every occurrence a distinct compiler identity, even for repeated paths.
    static class Source extends SimpleJavaFileObject {
        final String text;
        final Set<String> api = new HashSet<>();
        boolean syntax, hard, flow, missing;

        Source(int index, Path path) throws IOException {
            super(URI.create("mem:///View" + index + ".java"), Kind.SOURCE);
            text = read(path);
            hard = HARD.matcher(text).find();
            flow = FLOW.matcher(text).find();
        }

        public CharSequence getCharContent(boolean ignore) { return text; }
        boolean clean() { return !(syntax || hard || flow || missing); }

        void inspect(CompilationUnitTree unit) {
            for (Tree decl : unit.getTypeDecls()) {
                if (!(decl instanceof ClassTree type)) continue;
                String owner = unit.getPackageName() + "." + type.getSimpleName();
                api.add(owner);
                for (Tree member : type.getMembers()) {
                    if (member instanceof MethodTree m && (type.getKind() == Tree.Kind.INTERFACE
                            || m.getModifiers().getFlags().contains(Modifier.PUBLIC))) {
                        api.add(owner + "#" + m.getName() + m.getParameters().stream()
                                .map(p -> p.getType().toString()).toList());
                    }
                }
            }
            if (api.isEmpty()) hard = true;
            new TreeScanner<Void, Void>() {
                public Void visitMethod(MethodTree m, Void unused) {
                    if (m.getBody() != null && m.getBody().getStatements().size() == 1
                            && m.getBody().getStatements().get(0) instanceof ThrowTree t
                            && t.getExpression() instanceof NewClassTree ex
                            && (ex.getIdentifier().toString().matches("(java\\.lang\\.)?UnsupportedOperationException")
                                || ex.getArguments().toString().contains("\"Stub!\""))) hard = true;
                    return super.visitMethod(m, unused);
                }
            }.scan(unit, null);
        }
    }

    static class Total {
        int files, syntax, hard, flow, missing, clean, chosen;
        void add(Source s, boolean winner) {
            files++;
            if (s.syntax) syntax++;
            if (s.hard) hard++;
            if (s.flow) flow++;
            if (s.missing) missing++;
            if (s.clean()) clean++;
            if (winner) chosen++;
        }
        String fields() {
            return files + "\t" + syntax + "\t" + hard + "\t" + flow + "\t" + missing + "\t" + clean;
        }
    }

    final StringBuilder out = new StringBuilder("kind\tlabel\tkey\tview\tfiles\tsyntax\thard\tflow\tmissing\tclean\tchoice\n");
    final List<Total> totals = new ArrayList<>();
    int unresolved;

    void compare(String[] row, List<Source> views) {
        int choice = 0;
        for (int i = 0; i < views.size(); i++) {
            Source s = views.get(i);
            s.missing = !s.api.containsAll(views.get(0).api);
            if (choice == 0 && s.clean()) choice = i + 1;
        }
        if (choice == 0) unresolved++;
        for (int i = 0; i < views.size(); i++) {
            if (i == totals.size()) totals.add(new Total());
            totals.get(i).add(views.get(i), choice == i + 1);
            Total file = new Total();
            file.add(views.get(i), choice == i + 1);
            out.append("file\t" + row[0] + "\t" + row[1] + "\t" + (i + 1) + "\t" + file.fields()
                    + "\t" + (choice == 0 ? "unresolved" : choice) + "\n");
        }
    }

    void report(Path manifest) throws IOException {
        var rows = read(manifest).lines().iterator();
        if (!rows.hasNext()) throw new IOException("empty manifest");
        JavaCompiler compiler = ToolProvider.getSystemJavaCompiler();
        int line = 0;
        try (var manager = compiler.getStandardFileManager(null, Locale.ROOT, StandardCharsets.UTF_8)) {
            while (rows.hasNext()) {
                List<String[]> batch = new ArrayList<>();
                List<Source> sources = new ArrayList<>();
                while (rows.hasNext() && sources.size() < 128) {
                    String[] row = rows.next().split("\t", -1);
                    line++;
                    if (row.length < 4 || Arrays.stream(row).anyMatch(String::isBlank)
                            || Arrays.stream(row, 2, row.length).anyMatch(p -> !p.endsWith(".java"))) {
                        throw new IOException("row " + line + ": expected label, key and at least two .java paths");
                    }
                    batch.add(row);
                    for (int i = 2; i < row.length; i++) {
                        sources.add(new Source(sources.size(), manifest.resolveSibling(row[i])));
                    }
                }
                var diagnostics = new DiagnosticCollector<JavaFileObject>();
                var options = List.of("-proc:none", "-source", "8", "-Xlint:-options", "-Xmaxerrs", "0");
                var task = (JavacTask) compiler.getTask(null, manager, diagnostics, options, null, sources);
                int index = 0;
                for (var unit : task.parse()) sources.get(index++).inspect(unit);
                if (index != sources.size()) throw new IOException("incomplete parse");
                for (var d : diagnostics.getDiagnostics()) {
                    if (d.getKind() != Diagnostic.Kind.ERROR) continue;
                    if (d.getSource() == null) throw new IOException(d.getMessage(Locale.ROOT));
                    ((Source) d.getSource()).syntax = true;
                }
                index = 0;
                for (var row : batch) {
                    int end = index + row.length - 2;
                    compare(row, sources.subList(index, end));
                    index = end;
                }
            }
        }
        for (int i = 0; i < totals.size(); i++) {
            Total t = totals.get(i);
            out.append("total\t-\t-\t" + (i + 1) + "\t" + t.fields() + "\t" + t.chosen + "\n");
        }
        out.append("total\t-\t-\tunresolved\t" + unresolved + "\t-\t-\t-\t-\t-\t-\n");
        System.out.writeBytes(out.toString().getBytes(StandardCharsets.UTF_8));
    }

    public static void main(String[] args) {
        if (args.length == 1 && args[0].equals("--help")) {
            System.out.println(HELP);
            return;
        }
        try {
            if (args.length != 1) throw new IOException(HELP);
            new JavaQuality().report(Path.of(args[0]));
        } catch (IOException | IllegalArgumentException e) {
            System.err.println("JavaQuality: " + e.getMessage());
            System.exit(2);
        }
    }
}
