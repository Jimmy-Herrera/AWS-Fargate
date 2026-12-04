import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.Statement;
import java.time.Instant;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class App {

    static String url;
    static boolean mysql;

    static String field(String json, String name) {
        Matcher m = Pattern.compile("\"" + name + "\"\\s*:\\s*\"([^\"]*)\"").matcher(json);
        return m.find() ? m.group(1) : "";
    }

    static void send(HttpExchange ex, int code, String body) throws IOException {
        byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
        ex.getResponseHeaders().set("Content-Type", "application/json");
        ex.sendResponseHeaders(code, bytes.length);
        try (OutputStream os = ex.getResponseBody()) {
            os.write(bytes);
        }
    }

    static Connection conn() throws Exception {
        if (mysql) {
            return DriverManager.getConnection(url, System.getenv("DB_USER"), System.getenv("DB_PASSWORD"));
        }
        return DriverManager.getConnection(url);
    }

    static void initDb() throws Exception {
        if (mysql) {
            String base = "jdbc:mysql://" + System.getenv("DB_HOST") + ":3306/";
            try (Connection c = DriverManager.getConnection(base, System.getenv("DB_USER"), System.getenv("DB_PASSWORD"));
                 Statement s = c.createStatement()) {
                s.execute("CREATE DATABASE IF NOT EXISTS " + System.getenv("DB_NAME"));
            }
            url = base + System.getenv("DB_NAME");
        }
        try (Connection c = conn(); Statement s = c.createStatement()) {
            if (mysql) {
                s.execute("CREATE TABLE IF NOT EXISTS users (id INT AUTO_INCREMENT PRIMARY KEY, username VARCHAR(100) NOT NULL UNIQUE, password VARCHAR(100) NOT NULL)");
                s.execute("CREATE TABLE IF NOT EXISTS login_logs (id INT AUTO_INCREMENT PRIMARY KEY, username VARCHAR(100), success INT, created_at VARCHAR(50))");
                s.execute("INSERT IGNORE INTO users (username, password) VALUES ('admin', '1234')");
            } else {
                s.execute("CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT NOT NULL UNIQUE, password TEXT NOT NULL)");
                s.execute("CREATE TABLE IF NOT EXISTS login_logs (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, success INTEGER, created_at TEXT)");
                s.execute("INSERT OR IGNORE INTO users (username, password) VALUES ('admin', '1234')");
            }
        }
    }

    static void login(HttpExchange ex) throws IOException {
        if (!ex.getRequestMethod().equals("POST")) {
            send(ex, 405, "{\"error\":\"Metodo no permitido\"}");
            return;
        }
        String body = new String(ex.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
        String username = field(body, "username");
        String password = field(body, "password");
        boolean valid = false;

        try (Connection c = conn()) {
            try (PreparedStatement ps = c.prepareStatement("SELECT 1 FROM users WHERE username = ? AND password = ?")) {
                ps.setString(1, username);
                ps.setString(2, password);
                try (ResultSet rs = ps.executeQuery()) {
                    valid = rs.next();
                }
            }
            try (PreparedStatement ps = c.prepareStatement("INSERT INTO login_logs (username, success, created_at) VALUES (?, ?, ?)")) {
                ps.setString(1, username);
                ps.setInt(2, valid ? 1 : 0);
                ps.setString(3, Instant.now().toString());
                ps.executeUpdate();
            }
        } catch (Exception e) {
            send(ex, 500, "{\"error\":\"Error interno\"}");
            return;
        }

        if (valid) {
            send(ex, 200, "{\"valid\":true,\"message\":\"Credenciales validas\"}");
        } else {
            send(ex, 401, "{\"valid\":false,\"message\":\"Credenciales invalidas\"}");
        }
    }

    public static void main(String[] args) throws Exception {
        mysql = "mysql".equals(System.getenv("DB_TYPE"));
        Class.forName("org.sqlite.JDBC");
        Class.forName("com.mysql.cj.jdbc.Driver");

        if (!mysql) {
            String path = System.getenv().getOrDefault("DB_PATH", "/data/auth.db");
            Files.createDirectories(Path.of(path).getParent());
            url = "jdbc:sqlite:" + path;
        }
        initDb();

        HttpServer server = HttpServer.create(new InetSocketAddress(8001), 0);
        server.createContext("/login", App::login);
        server.createContext("/health", ex -> send(ex, 200, "{\"status\":\"ok\"}"));
        server.start();
        System.out.println("Auth API en puerto 8001");
    }
}