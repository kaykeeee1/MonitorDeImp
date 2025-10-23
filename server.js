import express from "express";
const app = express();
app.use(express.json());

app.post("/api/impressoras", (req, res) => {
  console.log("📦 Dados recebidos:", req.body);
  res.status(200).send("OK");
});

app.listen(3000, () => console.log("Servidor backend rodando na porta 3000"));
