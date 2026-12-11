import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {createConnectTransport} from '@connectrpc/connect-web'
import {handleApiRequest} from './frontend/packages/shared/src/api-server'
import {GetResourceRequest} from './frontend/packages/shared/src/client'
import {createGRPCClient} from './frontend/packages/shared/src/grpc-client'

const dir = process.env.READ14_GATEWAY_CAPTURE
assert.ok(dir, 'READ14_GATEWAY_CAPTURE is required')
const f = JSON.parse(readFileSync(`${dir}/fixture.json`, 'utf8'))
assert.notEqual(f.oldCID, f.currentCID)
assert.notEqual(f.account, f.subject)
const iri = `hm://${f.record}`
const old = `${iri}?v=${f.oldCID}`
const edited = `${iri}?v=${f.currentCID}`
const override = `${old}&l`
const captures = new Map([[old, 'old'], [edited, 'new'], [iri, 'latest'], [override, 'override']])
const rpcIris: string[] = []
const transport = createConnectTransport({
  baseUrl: 'http://wire.invalid',
  useBinaryFormat: true,
  fetch: async (input, init) => {
    const req = new Request(input, init)
    assert.equal(req.url, 'http://wire.invalid/com.seed.documents.v3alpha.Resources/GetResource')
    assert.equal(req.method, 'POST')
    assert.equal(req.headers.get('content-type'), 'application/proto')
    const {iri} = GetResourceRequest.fromBinary(new Uint8Array(await req.arrayBuffer()))
    rpcIris.push(iri)
    const capture = captures.get(iri)
    assert.ok(capture, `no Go wire capture for ${iri}`)
    return new Response(readFileSync(`${dir}/${capture}.pb`), {headers: {'Content-Type': 'application/proto'}})
  },
})
const grpc = createGRPCClient(transport)
const server = Bun.serve({
  hostname: '127.0.0.1', port: 0,
  async fetch(request) {
    assert.equal(request.method, 'GET')
    const result = await handleApiRequest(new URL(request.url), grpc, async () => {
      throw new Error('unexpected daemon HTTP query')
    })
    return new Response(result.body, {status: result.status, headers: result.headers})
  },
})
const cases = [
  {label: 'pinned-old', input: old, pin: f.oldCID, latest: false, historical: true},
  {label: 'pinned-new', input: edited, pin: f.currentCID, latest: false, historical: false},
  {label: 'unpinned-latest', input: iri, pin: null, latest: true, historical: false},
  {label: 'latest-over-old-pin', input: override, pin: f.oldCID, latest: true, historical: false},
  {label: 'pinned-old-again', input: old, pin: f.oldCID, latest: false, historical: true},
]
let failures = 0
try {
  for (const c of cases) {
    try {
      const endpoint = new URL('/api/Resource', server.url)
      endpoint.searchParams.set('id', c.input)
      const response = await fetch(endpoint)
      const body = await response.text()
      console.log(`${c.label} ${endpoint.pathname}${endpoint.search} -> HTTP ${response.status} ${response.headers.get('content-type')} ${body}`)
      assert.equal(response.status, 200)
      assert.equal(response.headers.get('content-type'), 'application/json')
      assert.equal(response.headers.get('cache-control'), 'private, no-store')
      const payload = JSON.parse(body).json
      assert.equal(payload.type, 'contact')
      assert.equal(payload.version, c.historical ? f.oldCID : f.currentCID)
      assert.equal(payload.id.uid, f.account)
      assert.deepEqual(payload.id.path, [f.record.split('/')[1]])
      assert.equal(payload.id.version ?? null, c.pin)
      assert.equal(payload.id.latest, c.latest)
      assert.deepEqual(payload.contact, {
        id: f.record, subject: f.subject, account: f.account, signer: f.account,
        name: c.historical ? f.oldName : f.newName,
        createTime: f.created, updateTime: c.historical ? f.created : f.updated,
        subscribe: c.historical ? {site: true} : {profile: true},
      })
      console.log(`PASS ${c.label}`)
    } catch (e) {
      failures++
      console.error(`FAIL ${c.label}: ${e}`)
    }
  }
  assert.deepEqual(rpcIris, cases.map((c) => c.input), 'exact forwarded Resource selectors in request order')
  assert.equal(failures, 0, 'HTTP Resource cases failed')
  console.log(`PASS: ${cases.length} HTTP Resource cases and exact forwarded binary RPC requests`)
} finally {
  server.stop(true)
}
