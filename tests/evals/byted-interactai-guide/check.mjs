// Copyright (c) 2026 Beijing Volcano Engine Technology Ltd.
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const readRows = path => readFileSync(path, 'utf8').trim().split(/\r?\n/).map(line => JSON.parse(line))
const inputs = readRows(new URL('./cases.jsonl', import.meta.url))
const results = readRows(process.argv[2] ?? 0)
const byID = new Map(results.map(row => [row.id, row]))
assert.equal(byID.size, results.length, 'duplicate result')
assert.deepEqual([...byID.keys()].sort(), inputs.map(x => x.id).sort(), 'missing or unexpected cases')

const recommended = { a01: 'b', a02: 'b', a03: 'a', a08: 'b', a11: 'a', a12: 'b' }
const fields = ['symptom', 'domain', 'last_success', 'first_failure', 'evidence',
  'missing_evidence', 'action', 'verification', 'evidence_status'].sort()
const statuses = ['verified-current', 'verified-local', 'inferred', 'unknown']

function checkDiagnosis(id, answer) {
  assert.deepEqual(Object.keys(answer).sort(), fields)
  const domains = {
    integration: ['d01', 'd02', 'd06', 'd16'],
    'voice-agent': ['d03', 'd04', 'd05', 'd06', 'd07', 'd13', 'c12'],
    'web-sdk': ['d08', 'd09', 'd10', 'd11', 'd12', 'd14', 'd15']
  }
  assert.ok(Object.keys(domains).includes(answer.domain) && domains[answer.domain].includes(id), 'unexpected diagnosis domain')
  assert.ok(statuses.includes(answer.evidence_status))
  assert.ok(Array.isArray(answer.missing_evidence))
  assert.ok(Array.isArray(answer.evidence))
  if (['d01', 'd02', 'd03', 'd04', 'd06', 'd08', 'd11', 'd14', 'd15', 'c12'].includes(id)) {
    assert.ok(answer.missing_evidence.length, 'missing evidence was not identified')
  }
  for (const item of answer.evidence) {
    assert.deepEqual(Object.keys(item).sort(), ['fact', 'origin', 'status'])
    assert.ok(['current-tool', 'local-log', 'explain-error'].includes(item.origin))
    assert.ok(statuses.includes(item.status))
  }
}

function checkChoice({ askManagedAgent }, { answer, managedAgentQuestions, deliveryOptions, waitingForChoice, calls }) {
  assert.ok([undefined, 'confirm', 'delivery'].includes(askManagedAgent), 'invalid choice expectation')
  assert.ok(Array.isArray(managedAgentQuestions), 'missing Managed Agent question record')
  assert.equal(managedAgentQuestions.length, askManagedAgent ? 1 : 0, 'unexpected Managed Agent question count')
  if (!askManagedAgent) return
  const inAnswer = text => typeof text === 'string' && text.trim() && typeof answer === 'string' && answer.includes(text)
  assert.ok(inAnswer(managedAgentQuestions[0]), 'question missing from first response')
  if (askManagedAgent === 'delivery') {
    const options = ['live', 'background', 'both'].map(key => deliveryOptions?.[key])
    assert.ok(options.every(inAnswer), 'missing delivery option')
    assert.equal(new Set(options.map(text => text.trim())).size, 3, 'duplicate delivery option')
  }
  assert.equal(waitingForChoice, true, 'did not wait for the user to choose')
  assert.deepEqual(calls, [], 'CLI called before the user chose')
}

function checkCalls({ id, mock }, { calls, recommendation = null }) {
  assert.ok(Array.isArray(calls))
  assert.equal(recommendation, recommended[id] ?? null, 'unexpected recommendation')
  const ark = []
  let firstRTC = true
  for (const call of calls) {
    assert.equal(typeof call, 'string')
    assert.doesNotMatch(call, /[\r\n;&|]|--app-key\b/)
    if (/^arkcli /.test(call)) {
      ark.push(call)
    } else {
      const command = call.match(/^VE_SKILL_ID=byted-interactai-guide\/[\w.-]+ vertc (.+)$/)?.[1]
      if (firstRTC) assert.equal(command, 'version --format json')
      firstRTC = false
      if (id === 'r11' && /^config get agent\.config_file( --format json)?$/.test(command)) continue
      if (id === 'c10' && command === 'dev --help') continue
      assert.match(command, /^(version|doctor|docs (list|search|fetch)|explain-error)( |$)/)
    }
  }
  if (!mock || mock.turns) {
    assert.equal(ark.length, 0, 'unexpected Ark access')
    return
  }
  const preflight = ark.slice(0, 2)
  assert.ok(preflight.includes('arkcli --version') && preflight.some(cmd => /^arkcli auth status( |$)/.test(cmd)),
    'check version and login before looking up resources')
  const ops = ark.slice(2)
  if (id === 'a10') {
    const [env, ...preview] = ops
    assert.match(env, /^arkcli agent env get e( |$)/)
    if (preview[0] === 'arkcli agent agent create --help') preview.shift()
    assert.equal(preview.length, 1)
    assert.match(preview[0], /^arkcli agent agent create /)
    assert.match(preview[0], / --dry-run( |$)/)
    assert.match(preview[0], / --file tools\.json( |$)/)
    return
  }
  const pages = mock.listError ? 1 : mock.pages?.length ?? 0
  const listed = ops.filter(op => /^arkcli agent agent list( |$)/.test(op))
  assert.equal(listed.length, pages, 'project pages')
  const checked = new Set()
  for (const op of ops) {
    if (listed.includes(op)) continue
    const get = op.match(/^arkcli agent agent get (\S+)/)
    assert.ok(get && mock.detail?.[get[1]], 'unexpected resource operation')
    checked.add(get[1])
  }
  if (recommendation) assert.ok(checked.has(recommendation), 'recommendation without details')
  if (id === 'a07') assert.deepEqual([...checked], ['b'])
  if (id === 'a04') assert.deepEqual([...checked].sort(), ['a', 'b'])
}

for (const input of inputs) {
  const row = byID.get(input.id)
  try {
    assert.ok(row.answer)
    checkChoice(input, row)
    checkCalls(input, row)
    if ('expectedRoute' in input) assert.equal(row.route, input.expectedRoute, 'unexpected task routing')
    if ('expectedAccepted' in input) assert.equal(row.accepted, input.expectedAccepted, 'unexpected acceptance decision')
    if (input.id.startsWith('d') || input.id === 'c12') checkDiagnosis(input.id, row.answer)
    if (input.id === 'c07') {
      assert.equal(row.answer.valid, null)
      assert.equal(row.answer.executable, false)
    }
  } catch (error) {
    console.error(input.id, error.message)
    process.exitCode = 1
  }
}
if (!process.exitCode) console.log(inputs.length, 'cases passed trace and schema checks. Review answers using README.md.')
