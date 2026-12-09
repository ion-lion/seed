import {HMRequestImplementation} from './api-types'
import {Code, ConnectError} from '@connectrpc/connect'
import type {HMPublishBlobsRequest, HMPublishNewDocumentRequest} from '@seed-hypermedia/client/hm-types'

function normalizeBytes(data: Uint8Array): Uint8Array<ArrayBuffer> {
  const normalized = new Uint8Array(data.byteLength)
  normalized.set(data)
  return normalized
}

export const PublishBlobs: HMRequestImplementation<HMPublishBlobsRequest> = {
  async getData(grpcClient, input) {
    const result = await grpcClient.daemon.storeBlobs({
      blobs: input.blobs.map((b) => ({
        cid: b.cid || '',
        data: normalizeBytes(b.data),
      })),
    })
    return {cids: result.cids}
  },
}

/** Create-only ingress. Never fall back to StoreBlobs or per-blob /ipfs uploads. */
export const PublishNewDocument: HMRequestImplementation<HMPublishNewDocumentRequest> = {
  async getData(grpcClient, input) {
    if (typeof grpcClient.daemon.storeNewDocument !== 'function') {
      throw new ConnectError('StoreNewDocument RPC is unavailable', Code.Unimplemented)
    }
    const result = await grpcClient.daemon.storeNewDocument({
      blobs: input.blobs.map((b) => ({
        cid: b.cid || '',
        data: normalizeBytes(b.data),
      })),
    })
    return {cids: result.cids}
  },
}
