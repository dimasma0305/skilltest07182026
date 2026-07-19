import java.io.IOException;
import java.io.ObjectInputStream;
import java.io.Serializable;
import java.nio.file.Files;
import java.nio.file.Path;

public class ArchiveJob implements Serializable {
    private static final long serialVersionUID = 1L;
    private String reportPath;
    public ArchiveJob(String reportPath) { this.reportPath = reportPath; }
    private void readObject(ObjectInputStream input) throws IOException, ClassNotFoundException {
        input.defaultReadObject();
        Files.writeString(Path.of("/tmp/result"), Files.readString(Path.of(reportPath)));
    }
}
