import os
import sqlite3
from flask import Flask, request, jsonify

app = Flask(__name__)
DB_TYPE = os.environ.get("DB_TYPE", "sqlite")

def get_db():
    if DB_TYPE == "mysql":
        import pymysql
        from pymysql.constants import CLIENT
        return pymysql.connect(
            host=os.environ["DB_HOST"],
            user=os.environ["DB_USER"],
            password=os.environ["DB_PASSWORD"],
            database=os.environ["DB_NAME"],
            client_flag=CLIENT.FOUND_ROWS,
            cursorclass=pymysql.cursors.DictCursor,
        )
    path = os.environ.get("DB_PATH", "/data/users.db")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    conn = sqlite3.connect(path)
    conn.row_factory = sqlite3.Row
    return conn

def run(sql, params=(), fetch=None):
    conn = get_db()
    cur = conn.cursor()
    if DB_TYPE == "mysql":
        sql = sql.replace("?", "%s")
    cur.execute(sql, params)
    data = None
    if fetch == "one":
        row = cur.fetchone()
        data = dict(row) if row else None
    elif fetch == "all":
        data = [dict(r) for r in cur.fetchall()]
    conn.commit()
    result = {"data": data, "lastrowid": cur.lastrowid, "rowcount": cur.rowcount}
    conn.close()
    return result

def init_db():
    if DB_TYPE == "mysql":
        import pymysql
        conn = pymysql.connect(
            host=os.environ["DB_HOST"],
            user=os.environ["DB_USER"],
            password=os.environ["DB_PASSWORD"],
        )
        conn.cursor().execute("CREATE DATABASE IF NOT EXISTS " + os.environ["DB_NAME"])
        conn.close()
        run("CREATE TABLE IF NOT EXISTS users_table (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(100) NOT NULL, email VARCHAR(100) NOT NULL, password VARCHAR(100) NOT NULL)")
    else:
        run("CREATE TABLE IF NOT EXISTS users_table (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT NOT NULL, password TEXT NOT NULL)")

@app.route("/users", methods=["POST"])
def create_user():
    d = request.get_json()
    r = run("INSERT INTO users_table (name, email, password) VALUES (?, ?, ?)", (d["name"], d["email"], d["password"]))
    return jsonify({"id": r["lastrowid"], "name": d["name"], "email": d["email"]}), 201

@app.route("/users", methods=["GET"])
def list_users():
    r = run("SELECT id, name, email FROM users_table", fetch="all")
    return jsonify(r["data"])

@app.route("/users/<int:user_id>", methods=["GET"])
def get_user(user_id):
    r = run("SELECT id, name, email FROM users_table WHERE id = ?", (user_id,), fetch="one")
    if r["data"] is None:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify(r["data"])

@app.route("/users/<int:user_id>", methods=["PUT"])
def update_user(user_id):
    d = request.get_json()
    r = run("UPDATE users_table SET name = ?, email = ?, password = ? WHERE id = ?", (d["name"], d["email"], d["password"], user_id))
    if r["rowcount"] == 0:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify({"id": user_id, "name": d["name"], "email": d["email"]})

@app.route("/users/<int:user_id>", methods=["DELETE"])
def delete_user(user_id):
    r = run("DELETE FROM users_table WHERE id = ?", (user_id,))
    if r["rowcount"] == 0:
        return jsonify({"error": "Usuario no encontrado"}), 404
    return jsonify({"mensaje": "Usuario eliminado"})

init_db()

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000)