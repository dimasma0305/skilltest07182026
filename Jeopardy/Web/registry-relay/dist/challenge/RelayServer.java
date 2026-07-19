import java.nio.file.Files;
import java.nio.file.Path;
import java.rmi.RemoteException;
import java.rmi.registry.LocateRegistry;
import java.rmi.registry.Registry;
import java.rmi.server.UnicastRemoteObject;


public class RelayServer extends UnicastRemoteObject implements Maintenance {
    private static final int PORT = 1337;

    protected RelayServer(EndpointSocketFactory socketFactory) throws RemoteException {
        super(PORT, socketFactory, socketFactory);
    }

    public String status() {
        return "relay ready; reports are addressed by installed path";
    }

    public String readReport(String path) throws RemoteException {
        try {
            return Files.readString(Path.of(path));
        } catch (Exception error) {
            return "read failed: " + error.getMessage();
        }
    }

    public static void main(String[] args) throws Exception {
        System.setProperty("java.rmi.server.hostname", "127.0.0.1");
        EndpointSocketFactory socketFactory = new EndpointSocketFactory();
        Registry registry = LocateRegistry.createRegistry(PORT, socketFactory, socketFactory);
        registry.rebind("Maintenance", new RelayServer(socketFactory));
        Thread.currentThread().join();
    }
}
