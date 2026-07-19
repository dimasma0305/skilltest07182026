import java.io.IOException;
import java.io.Serializable;
import java.net.ServerSocket;
import java.net.Socket;
import java.rmi.server.RMIClientSocketFactory;
import java.rmi.server.RMIServerSocketFactory;


public final class EndpointSocketFactory
        implements RMIClientSocketFactory, RMIServerSocketFactory, Serializable {
    private static final long serialVersionUID = 1L;

    private static volatile String routeHost;
    private static volatile int routePort;

    public static void routeThrough(String host, int port) {
        if (host == null || host.isBlank()) {
            throw new IllegalArgumentException("endpoint host is required");
        }
        if (port < 1 || port > 65535) {
            throw new IllegalArgumentException("endpoint port is out of range");
        }
        routeHost = host;
        routePort = port;
    }

    @Override
    public Socket createSocket(String host, int port) throws IOException {
        String selectedHost = routeHost;
        int selectedPort = routePort;
        if (selectedHost != null && selectedPort > 0) {
            return new Socket(selectedHost, selectedPort);
        }
        return new Socket(host, port);
    }

    @Override
    public ServerSocket createServerSocket(int port) throws IOException {
        return new ServerSocket(port);
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof EndpointSocketFactory;
    }

    @Override
    public int hashCode() {
        return EndpointSocketFactory.class.getName().hashCode();
    }
}
