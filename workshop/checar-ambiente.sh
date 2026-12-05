#!/usr/bin/env bash
# Confere se o ambiente está pronto para o workshop.
ok=0

check() { # $1 = descrição, $2 = 0 se passou
  if [ "$2" -eq 0 ]; then echo "✅ $1"; else echo "❌ $1"; ok=1; fi
}

PROJECT=$(gcloud config get project 2>/dev/null)
[ -n "$PROJECT" ]; check "Projeto configurado: ${PROJECT:-nenhum} (use: gcloud config set project SEU_PROJECT_ID)" $?

if [ -n "$PROJECT" ]; then
  gcloud projects describe "$PROJECT" >/dev/null 2>&1
  check "Acesso ao projeto $PROJECT" $?

  BILLING=$(gcloud billing projects describe "$PROJECT" --format="value(billingEnabled)" 2>/dev/null)
  [ "$BILLING" = "True" ]; check "Faturamento habilitado (ative em Console → Faturamento)" $?
fi

if command -v terraform >/dev/null 2>&1; then
  TFV=$(terraform version 2>/dev/null | head -1 | sed -E 's/^Terraform v//')
  TFMIN=$(printf '%s\n' 1.5.0 "$TFV" | sort -V | head -1)
  [ "$TFMIN" = "1.5.0" ]; check "Terraform $TFV (precisa de 1.5 ou mais nova; veja \"Instalar o Terraform\" em workshop/00-preparacao.md)" $?
else
  check "Terraform instalado (veja \"Instalar o Terraform\" em workshop/00-preparacao.md)" 1
fi

ACCOUNT=$(gcloud config get account 2>/dev/null)
case "$ACCOUNT" in
  *@gmail.com) check "Conta pessoal: $ACCOUNT" 0 ;;
  *) echo "⚠️  Conta $ACCOUNT não é Gmail: regras da empresa ou faculdade podem bloquear a URL pública." ;;
esac

if [ $ok -eq 0 ]; then echo; echo "Tudo pronto para o workshop! 🚀"; else echo; echo "Corrija os itens com ❌ e rode de novo."; fi
exit $ok
