# Passo 3: O agente de IA no Cloud Run

Antes, confira se o build terminou (`STATUS` = `SUCCESS`):

```bash
gcloud builds list --limit 1
```

```bash
git checkout step-3
terraform apply
```

## O agente (ADK 2.0)

O código está em `src/agent/`. Vale olhar dois arquivos:

- `agent.go`: o agente do **ADK 2.0 (Agent Development Kit)**, versão para Go: um modelo Gemini,
  uma instrução ("responda em português, sobre Google Cloud e Terraform…") e
  uma **ferramenta**.
- `tools.go`: a ferramenta `deployment_info`. Quando alguém pergunta "onde você
  está rodando?", o agente decide sozinho chamar essa função e usa o resultado
  na resposta.

## O que entrou no Terraform

`cloudrun_agent.tf`: um `google_cloud_run_v2_service` que roda a imagem do
agente com a service account `agent-sa` e as variáveis de ambiente (projeto,
região, modelo).

No mesmo arquivo, o `api_calls_agent` dá à `api-sa` o papel `run.invoker` só
neste serviço: a API (do passo 4) vai ser a única identidade, além de você,
que pode chamar o agente. Criamos agora porque permissões novas demoram alguns
minutos para valer.

O agente é **privado**. Teste:

```bash
AGENT=$(terraform output -raw agent_url)

# Sem token: 403, ninguém de fora entra
curl -s -o /dev/null -w "%{http_code}\n" -X POST $AGENT/ask -d '{"question":"oi"}'

# Com o seu token (você é dono do projeto)
curl -s -X POST $AGENT/ask \
  -H "Authorization: Bearer $(gcloud auth print-identity-token)" \
  -d '{"question":"Onde você está rodando?"}'
```

> Recebeu `{"error":"erro ao gerar resposta"}`? Permissões novas levam de 1 a 4
> minutos para valer. Espere um pouco e tente de novo.

> ⏸️ **Pausa:** pergunte algo fora do assunto (uma receita, por exemplo) e veja
> o agente recusar. Onde está escrita essa regra? (Dica: `instruction` em
> `agent.go`.)
