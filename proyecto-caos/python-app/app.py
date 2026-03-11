import os, psycopg2
from flask import Flask, request, jsonify

app = Flask(__name__)

def get_db_connection():
    # FUGA: Crea conexión en cada llamada y no hay un pool
    return psycopg2.connect(
        host=os.environ['DB_HOST'],
        database=os.environ['DB_NAME'],
        user=os.environ['DB_USER'],
        password=os.environ['DB_PASSWORD']
    )

@app.route('/guardar', methods=['POST'])
def guardar():
    conn = get_db_connection()
    cur = conn.cursor()
    cur.execute("INSERT INTO personas (nombre, dni) VALUES (%s, %s)", 
                (request.json['nombre'], request.json['dni']))
    conn.commit()
    # No cerramos cur ni conn (FUGA)
    return jsonify({"status": "Python Caos: Guardado"}), 201

@app.route('/listar', methods=['GET'])
def listar():
    conn = get_db_connection()
    cur = conn.cursor()
    cur.execute("SELECT id, nombre, dni FROM personas")
    rows = cur.fetchall()
    personas = [{"id": r[0], "nombre": r[1], "dni": r[2]} for r in rows]
    return jsonify(personas)

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=3000)