const express = require("express");
const fs = require("fs");
const path = require("path");

const DB_TYPE = process.env.DB_TYPE || "sqlite";
let sqliteDb;
let pool;

async function initDb() {
  if (DB_TYPE === "mysql") {
    const mysql = require("mysql2/promise");
    const first = await mysql.createConnection({
      host: process.env.DB_HOST,
      user: process.env.DB_USER,
      password: process.env.DB_PASSWORD,
    });
    await first.query("CREATE DATABASE IF NOT EXISTS " + process.env.DB_NAME);
    await first.end();
    pool = mysql.createPool({
      host: process.env.DB_HOST,
      user: process.env.DB_USER,
      password: process.env.DB_PASSWORD,
      database: process.env.DB_NAME,
    });
    await pool.query("CREATE TABLE IF NOT EXISTS products (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(100) NOT NULL, price DOUBLE NOT NULL, description VARCHAR(255), stock INT NOT NULL)");
  } else {
    const Database = require("better-sqlite3");
    const dbPath = process.env.DB_PATH || "/data/products.db";
    fs.mkdirSync(path.dirname(dbPath), { recursive: true });
    sqliteDb = new Database(dbPath);
    sqliteDb.exec("CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, price REAL NOT NULL, description TEXT, stock INTEGER NOT NULL)");
  }
}

async function run(sql, params = [], fetch = null) {
  params = params.map((p) => (p === undefined ? null : p));
  if (DB_TYPE === "mysql") {
    const [result] = await pool.execute(sql, params);
    if (fetch === "one") return result[0] || null;
    if (fetch === "all") return result;
    return { lastId: result.insertId, changes: result.affectedRows };
  }
  const stmt = sqliteDb.prepare(sql);
  if (fetch === "one") return stmt.get(...params) || null;
  if (fetch === "all") return stmt.all(...params);
  const r = stmt.run(...params);
  return { lastId: r.lastInsertRowid, changes: r.changes };
}

const handle = (fn) => (req, res) =>
  fn(req, res).catch((e) => res.status(500).json({ error: e.message }));

const app = express();
app.use(express.json());

app.post("/products", handle(async (req, res) => {
  const { name, price, description, stock } = req.body;
  const r = await run("INSERT INTO products (name, price, description, stock) VALUES (?, ?, ?, ?)", [name, price, description, stock]);
  res.status(201).json({ id: r.lastId, name, price, description, stock });
}));

app.get("/products", handle(async (req, res) => {
  res.json(await run("SELECT * FROM products", [], "all"));
}));

app.get("/products/:id", handle(async (req, res) => {
  const p = await run("SELECT * FROM products WHERE id = ?", [req.params.id], "one");
  if (!p) return res.status(404).json({ error: "Producto no encontrado" });
  res.json(p);
}));

app.put("/products/:id", handle(async (req, res) => {
  const { name, price, description, stock } = req.body;
  const r = await run("UPDATE products SET name = ?, price = ?, description = ?, stock = ? WHERE id = ?", [name, price, description, stock, req.params.id]);
  if (r.changes === 0) return res.status(404).json({ error: "Producto no encontrado" });
  res.json({ id: Number(req.params.id), name, price, description, stock });
}));

app.delete("/products/:id", handle(async (req, res) => {
  const r = await run("DELETE FROM products WHERE id = ?", [req.params.id]);
  if (r.changes === 0) return res.status(404).json({ error: "Producto no encontrado" });
  res.json({ mensaje: "Producto eliminado" });
}));

initDb().then(() => {
  app.listen(8003, "0.0.0.0", () => console.log("Products API en puerto 8003"));
});