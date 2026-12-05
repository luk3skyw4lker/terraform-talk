# Para casa: deploy automático sem chaves

No workshop, você rodou `terraform apply` na mão. Aqui o GitHub Actions faz
isso a cada push na `main`: build das imagens e `apply` com a tag do commit.

O detalhe importante: **nenhuma chave de service account vai para o GitHub**.
O Actions apresenta um token OIDC ("sou o repositório X") e o Google Cloud
troca esse token por uma credencial temporária. Isso se chama Workload
Identity Federation.

## 1. Faça um fork

Faça um fork deste repositório na sua conta do GitHub. O CI vai rodar no seu
fork, no seu projeto do Google Cloud.

## 2. Ligue o módulo de CI

O módulo de CI está na branch `main` (as branches `step-*` não têm o
`ci.tf`). Volte para ela:

```bash
git checkout main
```

No `terraform/terraform.tfvars`, acrescente:

```hcl
enable_ci   = true
github_repo = "seu-usuario/terraform-talk"
```

E aplique:

```bash
cd terraform
terraform apply
```

São 9 recursos novos: duas APIs, o pool e o provider de identidade, a
service account `ci-deploy`, os papéis dela e a permissão para o seu
repositório assumir essa identidade. Anote as duas saídas novas:

```bash
terraform output ci_provider
terraform output ci_service_account
```

> **Simplificação do workshop:** a `ci-deploy` recebe `roles/editor`, além de
> papéis para gerenciar IAM e Cloud Run. É prático para aprender, mas é
> amplo demais. Num projeto real, dê só os papéis de cada recurso que o CI
> gerencia.

## 3. Configure as variáveis no GitHub

No seu fork: **Settings → Secrets and variables → Actions → aba Variables**.
Crie estas quatro (são variáveis, não secrets: nenhuma delas é sigilosa):

| Variável | Valor |
|---|---|
| `GCP_PROJECT_ID` | o ID do seu projeto |
| `GCP_WIF_PROVIDER` | a saída `ci_provider` |
| `GCP_CI_SERVICE_ACCOUNT` | a saída `ci_service_account` |
| `TF_STATE_BUCKET` | `<seu-projeto>-tfstate` |

O GitHub desliga os workflows em forks novos: abra a aba **Actions** do seu
fork e clique em **I understand my workflows, go ahead and enable them**.

Enquanto `GCP_PROJECT_ID` não existir, o workflow é pulado. Por isso o
repositório original não tenta fazer deploy em lugar nenhum.

## 4. Faça um push

Mude algo no agente, por exemplo a `instruction` em `src/agent/agent.go`,
faça commit e push na `main`. Acompanhe na aba **Actions**. O workflow
(`.github/workflows/deploy.yml`):

1. pede o token OIDC e assume a `ci-deploy`;
2. roda o `gcloud builds submit` com a tag igual ao SHA do commit;
3. roda `terraform apply` com `image_tag` igual ao SHA. Como a tag mudou, o
   Cloud Run cria uma revisão nova.

Também dá para rodar na mão: aba **Actions → Deploy → Run workflow**.

## Se der errado

- **`Permission 'iam.serviceAccounts.getAccessToken' denied`:** o
  `github_repo` não bate com o nome do seu fork (maiúsculas contam). Corrija
  no `terraform.tfvars` e rode `terraform apply`. A permissão também pode
  levar alguns minutos para propagar.
- **O workflow nem aparece rodando:** confira se os workflows foram ativados
  na aba *Actions* do fork e se a variável `GCP_PROJECT_ID` foi criada na aba
  *Variables*, não em *Secrets*.
- **Recriar depois de um `destroy`:** o Google guarda um pool apagado por
  30 dias e não deixa criar outro com o mesmo ID nesse período. Restaure o
  antigo com
  `gcloud iam workload-identity-pools undelete github --location=global`
  e depois `terraform import 'google_iam_workload_identity_pool.github[0]' github`
  (faça o mesmo com o provider `github-oidc`), ou use outro projeto.

## Para desligar

Volte `enable_ci = false` e rode `terraform apply`: os 9 recursos são
apagados. Apague também as variáveis do repositório.
