# Passo 2: Identidade (service accounts e permissões)

```bash
git checkout step-2
terraform apply
```

## O que entrou

`iam.tf`: cada serviço ganha a **sua própria identidade** (service account) e
só as permissões de que precisa. Isso é o **menor privilégio**.

| Quem | Permissão | Para quê |
|---|---|---|
| `agent-sa` | `roles/aiplatform.user` | chamar o Gemini na Vertex AI |
| `api-sa` | `roles/datastore.user` | ler e gravar no Firestore |

Repare: a API **não** pode chamar o Gemini, e o agente **não** pode mexer no
banco. Se alguém invadir um serviço, o estrago fica limitado.

Repare também que o agente não usa nenhuma chave de API: o Cloud Run entrega
a identidade da service account para o código automaticamente.

> ⏸️ **Pausa:** abra o `iam.tf` no editor (`cloudshell edit iam.tf`, ou pela
> árvore de arquivos) e digite você mesmo um terceiro recurso, sem copiar:
> um `google_project_iam_member` que dá `roles/logging.logWriter` para o
> `agent-sa`. Rode `terraform plan` e veja o `+ create`. (Pode aplicar ou
> apagar depois; não muda nada no workshop.)
>
> Antes de ir para o próximo passo, guarde a sua alteração para o `git checkout`
> não reclamar: `git stash` (ou `git checkout -- .` para descartar). Se você
> aplicou o recurso, o próximo `apply` vai removê-lo; é esperado.
