#!/usr/bin/env bash
#
# push-branches.sh
# Allinea il fork (origin -> Rick-Roma) con tutti i branch di upstream (aidea-team),
# MANTENENDO invariato lezione-7 sul fork (contiene i tuoi commit).
#
# Prerequisiti:
#   - remote "upstream" configurato verso aidea-team
#   - autenticazione a GitHub attiva (PAT via credential helper, oppure SSH)
#
# Uso:
#   ./push-branches.sh            # push effettivo
#   ./push-branches.sh --dry-run  # mostra solo cosa farebbe, senza pushare

set -euo pipefail

# Branch da NON toccare sul fork (i tuoi commit vivono qui)
PROTECTED="lezione-7"

DRY_RUN=false
if [[ "${1:-}" == "--dry-run" ]]; then
  DRY_RUN=true
  echo "== DRY RUN: nessun push verrà eseguito =="
fi

# Assicura che i remote esistano
if ! git remote get-url upstream >/dev/null 2>&1; then
  echo "ERRORE: remote 'upstream' non trovato." >&2
  echo "Aggiungilo con:" >&2
  echo "  git remote add upstream https://github.com/aidea-team/mic-warehouse-handson.git" >&2
  exit 1
fi

echo ">>> Fetch da upstream..."
git fetch upstream --prune

# Elenca i branch di upstream, escludendo HEAD e i branch protetti
branches=$(git branch -r \
  | grep 'upstream/' \
  | grep -v 'HEAD' \
  | sed 's#.*upstream/##' \
  | grep -vx "$PROTECTED")

echo ">>> Branch che verranno pushati su origin (fork):"
echo "$branches" | sed 's/^/    /'
echo ">>> Escluso (mantenuto invariato sul fork): $PROTECTED"
echo

for b in $branches; do
  echo ">>> push $b"
  if $DRY_RUN; then
    echo "    (dry-run) git push origin refs/remotes/upstream/$b:refs/heads/$b"
  else
    git push origin "refs/remotes/upstream/$b:refs/heads/$b"
  fi
done

echo
echo ">>> Fatto."
