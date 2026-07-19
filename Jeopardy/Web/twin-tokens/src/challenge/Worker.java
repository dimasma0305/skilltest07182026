import java.io.FileInputStream;
import java.io.ObjectInputStream;

public class Worker {
    public static void main(String[] args) throws Exception {
        try (ObjectInputStream input = new ObjectInputStream(new FileInputStream("/tmp/queue/current.bin"))) {
            Object job = input.readObject();
            System.out.println("processed " + job.getClass().getName());
        }
    }
}
