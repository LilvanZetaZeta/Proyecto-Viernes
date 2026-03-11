const express = require('express');
const { Client } = require('pg');
const app = express();
app.use(express.json());

const getCfg = () => ({
    host: process.env.DB_HOST,
    user: process.env.DB_USER,
    password: process.env.DB_PASSWORD,
    database: process.env.DB_NAME,
    port: process.env.DB_PORT
});

app.post('/guardar', async (req, res) => {
    const client = new Client(getCfg());
    await client.connect(); // FUGA: No hay .end()
    await client.query('INSERT INTO personas (nombre, dni) VALUES ($1, $2)', [req.body.nombre, req.body.dni]);
    res.status(201).send("Node Caos: OK");
});

app.get('/listar', async (req, res) => {
    const client = new Client(getCfg());
    await client.connect(); // FUGA
    const result = await client.query('SELECT * FROM personas');
    res.json(result.rows);
});

app.listen(3000);