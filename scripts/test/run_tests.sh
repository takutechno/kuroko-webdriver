#!/usr/bin/env bash
set -u

SCRIPT_SOURCE="${BASH_SOURCE[0]}"
SCRIPT_DIR="${SCRIPT_SOURCE%/*}"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${ROOT_DIR}"

DOCKER_CMD="docker build --target test -t kwd:test ."
GO_CMD="go test ./... -v"

ATTEMPTED_COMMANDS=()
FALLBACK_ATTEMPTS=()
FAILURE_REASONS=()

record_attempt() {
  ATTEMPTED_COMMANDS+=("$1")
}

record_fallback() {
  FALLBACK_ATTEMPTS+=("$1")
}

record_failure_reason() {
  FAILURE_REASONS+=("$1")
}

print_failure_report_and_exit() {
  echo "TEST_RUNNER_STATUS=FAILED"
  echo "TEST_RUNNER_REPORT_START"
  echo "attempted_commands:"
  if [ "${#ATTEMPTED_COMMANDS[@]}" -eq 0 ]; then
    echo "- (none)"
  else
    for cmd in "${ATTEMPTED_COMMANDS[@]}"; do
      echo "- ${cmd}"
    done
  fi
  echo "failure_reasons:"
  if [ "${#FAILURE_REASONS[@]}" -eq 0 ]; then
    echo "- (none)"
  else
    for reason in "${FAILURE_REASONS[@]}"; do
      echo "- ${reason}"
    done
  fi
  echo "fallback_attempts:"
  if [ "${#FALLBACK_ATTEMPTS[@]}" -eq 0 ]; then
    echo "- (none)"
  else
    for attempt in "${FALLBACK_ATTEMPTS[@]}"; do
      echo "- ${attempt}"
    done
  fi
  echo "TEST_RUNNER_REPORT_END"
  exit 1
}

run_docker_tests() {
  record_attempt "${DOCKER_CMD}"
  echo "TEST_RUNNER_INFO=DOCKER_PREFERRED"
  if ${DOCKER_CMD}; then
    echo "TEST_RUNNER_STATUS=PASSED"
    echo "TEST_RUNNER_PATH=DOCKER"
    return 0
  fi
  record_failure_reason "Docker test execution failed: ${DOCKER_CMD}"
  return 1
}

run_go_tests() {
  record_attempt "${GO_CMD}"
  if ${GO_CMD}; then
    echo "TEST_RUNNER_STATUS=PASSED"
    echo "TEST_RUNNER_PATH=GO"
    return 0
  fi
  record_failure_reason "Go test execution failed: ${GO_CMD}"
  return 1
}

has_docker=0
has_go=0

if command -v docker >/dev/null 2>&1; then
  has_docker=1
else
  record_failure_reason "docker is not installed or not in PATH"
fi

if command -v go >/dev/null 2>&1; then
  has_go=1
else
  record_failure_reason "go is not installed or not in PATH"
fi

if [ "${has_docker}" -eq 1 ]; then
  if run_docker_tests; then
    exit 0
  fi
  if [ "${has_go}" -eq 1 ]; then
    record_fallback "docker -> go"
    if run_go_tests; then
      exit 0
    fi
  else
    record_fallback "docker -> go (skipped: go unavailable)"
  fi
  print_failure_report_and_exit
fi

if [ "${has_go}" -eq 1 ]; then
  record_fallback "docker unavailable -> go"
  if run_go_tests; then
    exit 0
  fi
  print_failure_report_and_exit
fi

print_failure_report_and_exit
