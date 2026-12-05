#!/usr/bin/env bash
# Recria as branches step-0 … step-4 a partir da branch atual.
# Cada branch tem todo o código (src/, cloudbuild.yaml, guia) e só os arquivos
# Terraform até aquele passo. Rodar de novo recria as branches do zero.
set -euo pipefail

SOURCE=$(git rev-parse --abbrev-ref HEAD)
ROOT=$(git rev-parse --show-toplevel)
WT=$(mktemp -d)
trap 'git -C "$ROOT" worktree remove --force "$WT" >/dev/null 2>&1 || true' EXIT

# Arquivos Terraform que cada passo adiciona.
STEP_FILES=(
  "versions.tf variables.tf terraform.tfvars.example"
  "apis.tf registry.tf outputs.tf"
  "iam.tf"
  "cloudrun_agent.tf"
  "firestore.tf cloudrun_api.tf"
)
# Quantos blocos "output" do outputs.tf final cada passo mantém (0 = sem arquivo).
OUTPUTS_KEPT=(0 1 1 2 3)

TITLES=(
  "passo 0: provider, variáveis e state remoto"
  "passo 1: APIs e Artifact Registry"
  "passo 2: service accounts e permissões"
  "passo 3: agente de IA no Cloud Run"
  "passo 4: Firestore e API pública"
)

git -C "$ROOT" worktree add --detach "$WT" "$SOURCE" >/dev/null
cd "$WT"
FINAL_TF=$(mktemp -d)
cp terraform/*.tf terraform/terraform.tfvars.example "$FINAL_TF"/

keep=()
for n in 0 1 2 3 4; do
  # shellcheck disable=SC2206
  keep+=(${STEP_FILES[$n]})
  rm -f terraform/*.tf terraform/terraform.tfvars.example
  for f in "${keep[@]}"; do cp "$FINAL_TF/$f" terraform/; done

  # outputs.tf parcial: mantém só os primeiros N blocos.
  if [ -f terraform/outputs.tf ]; then
    awk -v max="${OUTPUTS_KEPT[$n]}" '
      /^output / { count++ }
      count <= max { print }
    ' "$FINAL_TF/outputs.tf" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' > terraform/outputs.tf
  fi

  git add -A terraform
  git commit -q --allow-empty -m "workshop: ${TITLES[$n]}"
  git branch -f "step-$n" HEAD
  echo "step-$n -> $(git rev-parse --short HEAD) (${keep[*]})"
done
