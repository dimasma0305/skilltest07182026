import java.rmi.Remote;
import java.rmi.RemoteException;


public interface Maintenance extends Remote {
    String status() throws RemoteException;

    String readReport(String path) throws RemoteException;
}
