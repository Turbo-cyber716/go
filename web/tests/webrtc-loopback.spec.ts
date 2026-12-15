import { expect, test } from '@playwright/test'

test('Chromium negotiates a local WebRTC video stream and releases its resources', async ({ page }) => {
  await page.goto('about:blank')

  const result = await page.evaluate(async () => {
    const waitForIceGathering = (peer: RTCPeerConnection) => {
      if (peer.iceGatheringState === 'complete') return Promise.resolve()
      return new Promise<void>((resolve, reject) => {
        const timeout = window.setTimeout(() => reject(new Error('ICE gathering timed out')), 10000)
        peer.addEventListener('icegatheringstatechange', () => {
          if (peer.iceGatheringState === 'complete') {
            window.clearTimeout(timeout)
            resolve()
          }
        })
      })
    }

    const waitForConnection = (peer: RTCPeerConnection) => {
      if (peer.connectionState === 'connected') return Promise.resolve()
      return new Promise<void>((resolve, reject) => {
        const timeout = window.setTimeout(() => reject(new Error('Peer connection timed out')), 15000)
        peer.addEventListener('connectionstatechange', () => {
          if (peer.connectionState === 'connected') {
            window.clearTimeout(timeout)
            resolve()
          } else if (peer.connectionState === 'failed') {
            window.clearTimeout(timeout)
            reject(new Error('Peer connection failed'))
          }
        })
      })
    }

    const sender = new RTCPeerConnection({ iceServers: [] })
    const receiver = new RTCPeerConnection({ iceServers: [] })
    const canvas = document.createElement('canvas')
    canvas.width = 320
    canvas.height = 180
    const context = canvas.getContext('2d')
    if (!context) throw new Error('Canvas 2D context unavailable')
    context.fillRect(0, 0, canvas.width, canvas.height)
    const stream = canvas.captureStream(10)
    const [track] = stream.getVideoTracks()
    if (!track) throw new Error('Canvas video track unavailable')

    let receivedTrack = false
    let selectedCandidateType = ''
    let senderConnected = false
    let receiverConnected = false
    receiver.addEventListener('track', () => { receivedTrack = true }, { once: true })

    try {
      sender.addTrack(track, stream)
      const offer = await sender.createOffer()
      await sender.setLocalDescription(offer)
      await waitForIceGathering(sender)
      if (!sender.localDescription) throw new Error('Local offer missing')
      await receiver.setRemoteDescription(sender.localDescription)

      const answer = await receiver.createAnswer()
      await receiver.setLocalDescription(answer)
      await waitForIceGathering(receiver)
      if (!receiver.localDescription) throw new Error('Local answer missing')
      await sender.setRemoteDescription(receiver.localDescription)

      await Promise.all([waitForConnection(sender), waitForConnection(receiver)])
      const trackDeadline = Date.now() + 5000
      while (!receivedTrack && Date.now() < trackDeadline) {
        await new Promise((resolve) => window.setTimeout(resolve, 50))
      }
      if (!receivedTrack) throw new Error('Remote video track was not received')

      const stats = await sender.getStats()
      stats.forEach((item) => {
        if (item.type === 'candidate-pair' && item.state === 'succeeded' && (item.selected || item.nominated)) {
          const local = stats.get(item.localCandidateId)
          if (local?.type === 'local-candidate') selectedCandidateType = local.candidateType
        }
      })
      senderConnected = sender.connectionState === 'connected'
      receiverConnected = receiver.connectionState === 'connected'
    } finally {
      sender.close()
      receiver.close()
      stream.getTracks().forEach((mediaTrack) => mediaTrack.stop())
    }

    return {
      senderConnected,
      receiverConnected,
      receivedTrack,
      selectedCandidateType,
      senderClosed: sender.connectionState === 'closed',
      receiverClosed: receiver.connectionState === 'closed',
      trackEnded: track.readyState === 'ended',
    }
  })

  expect(result.senderConnected).toBe(true)
  expect(result.receiverConnected).toBe(true)
  expect(result.receivedTrack).toBe(true)
  expect(result.selectedCandidateType).toBe('host')
  expect(result.senderClosed).toBe(true)
  expect(result.receiverClosed).toBe(true)
  expect(result.trackEnded).toBe(true)
})
