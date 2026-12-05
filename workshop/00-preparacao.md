# Passo 0: Preparação

> **Faça isto antes do workshop** (leva uns 10 minutos). No dia, só vamos
> conferir que está tudo pronto.

## 1. Conta e faturamento

> **No DevFest Recife 2026 (5/12):** o evento dá créditos do Google Cloud para a
> turma. Resgate **antes de abrir o Cloud Shell**, com uma conta **@gmail.com
> pessoal** (contas Google Workspace não funcionam). Valem só hoje, até as 20h.
>
> - Link principal: <https://g.dev/credits/devfest-recife-1>
> - Reserva (se der erro ou se você já resgatou):
>   <https://g.dev/credits/gdg-recife-2-bkp>
> - Passo a passo oficial: <https://goo.gle/gcpcredits-en>
>
> O resgate cria uma conta de faturamento com os créditos. Ao criar o projeto
> (item 3), escolha essa conta; num projeto já criado, troque em
> **Faturamento → Alterar conta de faturamento**. Com os créditos, pule o
> item 2.

1. Use uma **conta Google pessoal (Gmail)**. Contas de empresa ou faculdade
   costumam ter regras que bloqueiam a URL pública que vamos criar.
2. Entre em <https://console.cloud.google.com> e ative o teste gratuito
   (pede um cartão, mas os créditos cobrem tudo; este workshop custa centavos).
3. Crie um projeto novo, por exemplo `workshop-terraform`. Anote o **ID do
   projeto** (aparece embaixo do nome, algo como `workshop-terraform-123456`).
4. Confira se o projeto está ligado a uma conta de faturamento em
   **Faturamento → Minhas contas de faturamento**.

## 2. Abra o Cloud Shell

No console, clique no ícone **>_** (Ativar Cloud Shell) no canto superior
direito. O Cloud Shell já vem com `gcloud` e `git` (e às vezes com o `terraform`).

```bash
git clone https://github.com/luk3skyw4lker/terraform-talk.git
cd terraform-talk
git checkout step-0
gcloud config set project SEU_PROJECT_ID
bash workshop/checar-ambiente.sh
```

Tudo ✅? Pronto para o workshop. Algum ❌? A mensagem diz o que fazer.

### O editor do Cloud Shell

Para ler e escrever os arquivos `.tf`, use o editor que vem no Cloud Shell
(parecido com o VS Code, com árvore de arquivos e destaque de sintaxe). Na pasta
do repositório, rode:

```bash
cloudshell workspace .
```

ou clique em **Abrir editor** na barra do Cloud Shell. O editor fica em cima e o
terminal embaixo: salve o arquivo no editor e rode os comandos no terminal. Para
abrir um arquivo específico: `cloudshell edit terraform/iam.tf`. Se preferir,
`nano` e `vim` também estão instalados.

### Instalar o Terraform

Se o `checar-ambiente.sh` reclamar do Terraform (não instalado ou versão
antiga), instale no Cloud Shell. Fica na sua pasta pessoal, que o Cloud Shell
guarda entre sessões:

```bash
mkdir -p ~/bin && cd ~/bin
curl -sSLo tf.zip https://releases.hashicorp.com/terraform/1.14.3/terraform_1.14.3_linux_amd64.zip
unzip -o tf.zip terraform && rm tf.zip
export PATH=~/bin:$PATH
echo 'export PATH=~/bin:$PATH' >> ~/.bashrc
cd ~/terraform-talk
terraform version
```

---

## No dia: state remoto e `terraform init`

O Terraform guarda num arquivo, o **state**, tudo o que ele já criou. Vamos
guardar esse arquivo num bucket do Cloud Storage, para não perder nada se o
Cloud Shell reiniciar.

O bucket do state é a única coisa que criamos fora do Terraform: ele precisa
existir antes do Terraform rodar (o problema do ovo e da galinha).

```bash
export PROJECT_ID=$(gcloud config get project)
gcloud storage buckets create gs://$PROJECT_ID-tfstate --location=us-central1

cd terraform
cp terraform.tfvars.example terraform.tfvars
sed -i "s/seu-projeto-aqui/$PROJECT_ID/" terraform.tfvars

terraform init -backend-config="bucket=$PROJECT_ID-tfstate"
terraform plan
```

O `plan` deve dizer **No changes**: ainda não descrevemos nenhum recurso.

### Os arquivos deste passo

- `versions.tf`: o **provider** `google` (com qual nuvem o Terraform conversa)
  e o **backend** `gcs` (onde fica o state).
- `variables.tf`: as entradas (`project_id`, `region`…). O mesmo código serve
  para qualquer projeto.
- `terraform.tfvars`: os valores das variáveis para o **seu** projeto (não vai
  para o git).

> ⏸️ **Pausa:** anote o ciclo que vamos repetir o workshop todo:
> **escrever → `terraform plan` → `terraform apply`**.
