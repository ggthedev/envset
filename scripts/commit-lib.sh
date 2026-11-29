# Shared by pr-text.sh and release-notes.sh (source it; it runs nothing).
# Reads Conventional Commit subjects and keeps @names from notifying anybody.

# type(scope)!: description
conventional='^([a-z]+)(\(([^)]*)\))?(!)?: (.+)$'

# kind <subject> sets type, scope, breaking and desc.
kind() {
  if [[ $1 =~ $conventional ]]; then
    type=${BASH_REMATCH[1]} scope=${BASH_REMATCH[3]} breaking=${BASH_REMATCH[4]} desc=${BASH_REMATCH[5]}
  else
    type=other scope="" breaking="" desc=$1
  fi
  case $type in
    feat | fix | perf | refactor | docs | test | ci | build | chore) ;;
    *) type=other ;;
  esac
}

# An @name from a commit message must not notify anybody.
quiet() { sed -E 's/(^|[^A-Za-z0-9_`.])@([A-Za-z0-9][A-Za-z0-9_\/-]*)/\1`@\2`/g'; }
