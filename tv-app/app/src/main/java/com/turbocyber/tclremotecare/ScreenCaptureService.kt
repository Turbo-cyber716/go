package com.turbocyber.tclremotecare

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONArray
import android.content.Intent
import android.content.pm.ServiceInfo
import android.media.projection.MediaProjection
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.util.Log
import org.json.JSONObject
import org.webrtc.DefaultVideoDecoderFactory
import org.webrtc.DefaultVideoEncoderFactory
import org.webrtc.EglBase
import org.webrtc.IceCandidate
import org.webrtc.MediaConstraints
import org.webrtc.PeerConnection
import org.webrtc.PeerConnectionFactory
import org.webrtc.ScreenCapturerAndroid
import org.webrtc.SdpObserver
import org.webrtc.SessionDescription
import org.webrtc.SurfaceTextureHelper
import org.webrtc.VideoSource
import org.webrtc.VideoTrack

/**
 * User-consented screen capture and WebRTC sender.
 * The service only starts from the Activity after the Android MediaProjection prompt succeeds.
 */
class ScreenCaptureService : Service() {
    private val mainHandler = Handler(Looper.getMainLooper())
    private var eglBase: EglBase? = null
    private var factory: PeerConnectionFactory? = null
    private var peerConnection: PeerConnection? = null
    private var capturer: ScreenCapturerAndroid? = null
    private var videoSource: VideoSource? = null
    private var videoTrack: VideoTrack? = null
    private var textureHelper: SurfaceTextureHelper? = null
    private var sessionId: String? = null
    private val httpClient = OkHttpClient()
    private val pendingRemoteCandidates = mutableListOf<IceCandidate>()

    override fun onCreate() {
        super.onCreate()
        active = this
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stopSelf()
            return START_NOT_STICKY
        }

        val resultCode = intent?.getIntExtra(EXTRA_RESULT_CODE, 0) ?: 0
        val resultData = if (Build.VERSION.SDK_INT >= 33) {
            intent?.getParcelableExtra(EXTRA_RESULT_DATA, Intent::class.java)
        } else {
            @Suppress("DEPRECATION")
            intent?.getParcelableExtra(EXTRA_RESULT_DATA)
        }
        sessionId = intent?.getStringExtra(EXTRA_SESSION_ID)
        val serverUrl = intent?.getStringExtra(EXTRA_SERVER_URL)?.trimEnd('/')
        val deviceToken = intent?.getStringExtra(EXTRA_DEVICE_TOKEN)
        if (resultCode == 0 || resultData == null || sessionId.isNullOrBlank() || serverUrl.isNullOrBlank() || deviceToken.isNullOrBlank()) {
            stopSelf()
            return START_NOT_STICKY
        }

        createNotificationChannel()
        val notification = buildNotification()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION)
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }

        loadICEServers(resultData, serverUrl, deviceToken, sessionId!!)
        return START_NOT_STICKY
    }

    private fun loadICEServers(permissionData: Intent, serverUrl: String, deviceToken: String, activeSessionId: String) {
        val request = Request.Builder()
            .url("$serverUrl/api/v1/sessions/$activeSessionId/ice-servers")
            .header("Authorization", "Bearer $deviceToken")
            .get()
            .build()
        Thread {
            try {
                httpClient.newCall(request).execute().use { response ->
                    val body = response.body?.string().orEmpty()
                    if (!response.isSuccessful) {
                        throw IllegalStateException("ICE configuration request failed: HTTP ${response.code}")
                    }
                    val payload = JSONObject(body)
                    val entries = payload.getJSONArray("ice_servers")
                    val servers = mutableListOf<PeerConnection.IceServer>()
                    for (index in 0 until entries.length()) {
                        val item = entries.getJSONObject(index)
                        val rawUrls = item.opt("urls")
                        val urls = if (rawUrls is JSONArray) {
                            (0 until rawUrls.length()).map { rawUrls.getString(it) }
                        } else {
                            listOf(item.optString("urls"))
                        }
                        val username = item.optString("username")
                        val password = item.optString("credential")
                        urls.filter { it.isNotBlank() }.forEach { url ->
                            val builder = PeerConnection.IceServer.builder(url)
                            if (username.isNotBlank() && password.isNotBlank()) {
                                builder.setUsername(username).setPassword(password)
                            }
                            servers.add(builder.createIceServer())
                        }
                    }
                    if (servers.isEmpty()) throw IllegalStateException("Server returned no ICE servers")
                    mainHandler.post {
                        if (active === this && sessionId == activeSessionId) {
                            try {
                                startWebRTC(permissionData, servers)
                                Log.i(TAG, "Screen capture service ready for session $activeSessionId")
                            } catch (error: Exception) {
                                Log.e(TAG, "Unable to start WebRTC screen capture", error)
                                stopSelf()
                            }
                        }
                    }
                }
            } catch (error: Exception) {
                Log.e(TAG, "Unable to load session ICE configuration", error)
                mainHandler.post { if (active === this) stopSelf() }
            }
        }.start()
    }

    private fun startWebRTC(permissionData: Intent, iceServers: List<PeerConnection.IceServer>) {
        if (factoryInitialized.compareAndSet(false, true)) {
            try {
                PeerConnectionFactory.initialize(
                    PeerConnectionFactory.InitializationOptions.builder(applicationContext).createInitializationOptions()
                )
            } catch (error: Exception) {
                factoryInitialized.set(false)
                throw error
            }
        }
        val egl = EglBase.create()
        eglBase = egl
        val peerFactory = PeerConnectionFactory.builder()
            .setVideoEncoderFactory(DefaultVideoEncoderFactory(egl.eglBaseContext, true, true))
            .setVideoDecoderFactory(DefaultVideoDecoderFactory(egl.eglBaseContext))
            .createPeerConnectionFactory()
        factory = peerFactory

        val config = PeerConnection.RTCConfiguration(iceServers)
        peerConnection = peerFactory.createPeerConnection(config, object : PeerConnection.Observer {
            override fun onSignalingChange(state: PeerConnection.SignalingState) = Unit
            override fun onIceConnectionChange(state: PeerConnection.IceConnectionState) {
                Log.i(TAG, "ICE state: " + state.name)
                if (state == PeerConnection.IceConnectionState.FAILED) {
                    Log.w(TAG, "ICE negotiation failed; keeping the user-authorized capture session alive for a possible ICE restart")
                }
            }
            override fun onIceConnectionReceivingChange(receiving: Boolean) = Unit
            override fun onIceGatheringChange(state: PeerConnection.IceGatheringState) = Unit
            override fun onIceCandidate(candidate: IceCandidate) {
                val payload = JSONObject()
                    .put("sdpMid", candidate.sdpMid ?: JSONObject.NULL)
                    .put("sdpMLineIndex", candidate.sdpMLineIndex)
                    .put("candidate", candidate.sdp)
                emitSignal("ice-candidate", payload)
            }
            override fun onIceCandidatesRemoved(candidates: Array<out IceCandidate>) = Unit
            override fun onAddStream(stream: org.webrtc.MediaStream) = Unit
            override fun onRemoveStream(stream: org.webrtc.MediaStream) = Unit
            override fun onDataChannel(dataChannel: org.webrtc.DataChannel) = Unit
            override fun onRenegotiationNeeded() = Unit
            override fun onAddTrack(receiver: org.webrtc.RtpReceiver, mediaStreams: Array<out org.webrtc.MediaStream>) = Unit
        }) ?: throw IllegalStateException("Unable to create PeerConnection")

        val source = peerFactory.createVideoSource(true)
        videoSource = source
        val helper = SurfaceTextureHelper.create("TCLRemoteCareScreenCapture", egl.eglBaseContext)
            ?: throw IllegalStateException("Unable to create SurfaceTextureHelper")
        textureHelper = helper
        val screenCapturer = ScreenCapturerAndroid(permissionData, object : MediaProjection.Callback() {
            override fun onStop() {
                Log.i(TAG, "MediaProjection stopped")
                emitSignal("end", JSONObject().put("reason", "media_projection_stopped"))
                stopSelf()
            }
        })
        capturer = screenCapturer
        screenCapturer.initialize(helper, applicationContext, source.capturerObserver)
        val metrics = resources.displayMetrics
        screenCapturer.startCapture(metrics.widthPixels.coerceAtLeast(1), metrics.heightPixels.coerceAtLeast(1), 15)

        val track = peerFactory.createVideoTrack("tcl-screen-track", source)
        videoTrack = track
        peerConnection?.addTrack(track, listOf("tcl-screen"))
    }

    fun handleSignal(signalType: String, payload: JSONObject?) {
        if (payload == null) return
        mainHandler.post {
            when (signalType) {
                "offer" -> acceptOffer(payload)
                "ice-candidate" -> {
                    val mid = if (payload.isNull("sdpMid")) null else payload.optString("sdpMid")
                    val candidate = IceCandidate(mid, payload.optInt("sdpMLineIndex"), payload.optString("candidate"))
                    if (peerConnection?.remoteDescription != null) {
                        peerConnection?.addIceCandidate(candidate)
                    } else {
                        pendingRemoteCandidates.add(candidate)
                    }
                }
                "end" -> stopSelf()
            }
        }
    }

    private fun acceptOffer(payload: JSONObject) {
        val sdp = payload.optString("sdp")
        if (sdp.isBlank()) {
            Log.w(TAG, "Received empty WebRTC offer")
            return
        }
        val peer = peerConnection ?: return
        val offer = SessionDescription(SessionDescription.Type.OFFER, sdp)
        peer.setRemoteDescription(object : SdpObserver {
            override fun onCreateSuccess(description: SessionDescription?) = Unit
            override fun onSetSuccess() {
                pendingRemoteCandidates.forEach { peer.addIceCandidate(it) }
                pendingRemoteCandidates.clear()
                peer.createAnswer(object : SdpObserver {
                    override fun onCreateSuccess(answer: SessionDescription?) {
                        if (answer == null) return
                        peer.setLocalDescription(object : SdpObserver {
                            override fun onCreateSuccess(description: SessionDescription?) = Unit
                            override fun onSetSuccess() {
                                emitSignal("answer", JSONObject().put("type", "answer").put("sdp", answer.description))
                            }
                            override fun onCreateFailure(error: String?) { Log.e(TAG, "Set local SDP failed: " + error) }
                            override fun onSetFailure(error: String?) { Log.e(TAG, "Set local SDP failed: " + error) }
                        }, answer)
                    }
                    override fun onSetSuccess() = Unit
                    override fun onCreateFailure(error: String?) { Log.e(TAG, "Create answer failed: " + error) }
                    override fun onSetFailure(error: String?) { Log.e(TAG, "Create answer failed: " + error) }
                }, MediaConstraints())
            }
            override fun onCreateFailure(error: String?) { Log.e(TAG, "Set remote SDP failed: " + error) }
            override fun onSetFailure(error: String?) { Log.e(TAG, "Set remote SDP failed: " + error) }
        }, offer)
    }

    private fun emitSignal(type: String, payload: JSONObject) {
        signalSender?.invoke(type, payload)
    }

    private fun createNotificationChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(CHANNEL_ID, "电视屏幕共享", NotificationManager.IMPORTANCE_LOW).apply {
                description = "电视屏幕正在按用户授权进行实时共享"
                setShowBadge(false)
            }
            getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
        }
    }

    private fun buildNotification(): Notification {
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, CHANNEL_ID)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }
        return builder.setSmallIcon(android.R.drawable.ic_menu_camera)
            .setContentTitle("TCL Remote Care 正在共享屏幕")
            .setContentText("屏幕画面正在通过加密 WebRTC 连接传输。点击电视端应用中的停止按钮可结束。")
            .setOngoing(true)
            .build()
    }

    override fun onDestroy() {
        if (active === this) {
            active = null
            onStopped?.invoke()
        }
        try { capturer?.stopCapture() } catch (_: Exception) { }
        try { capturer?.dispose() } catch (_: Exception) { }
        capturer = null
        videoTrack?.dispose()
        videoTrack = null
        try { peerConnection?.close() } catch (_: Exception) { }
        peerConnection?.dispose()
        peerConnection = null
        videoSource?.dispose()
        videoSource = null
        textureHelper?.dispose()
        textureHelper = null
        factory?.dispose()
        factory = null
        eglBase?.release()
        eglBase = null
        pendingRemoteCandidates.clear()
        stopForeground(true)
        super.onDestroy()
    }

    companion object {
        const val ACTION_STOP = "com.turbocyber.tclremotecare.action.STOP_CAPTURE"
        const val EXTRA_RESULT_CODE = "capture_result_code"
        const val EXTRA_RESULT_DATA = "capture_result_data"
        const val EXTRA_SESSION_ID = "control_session_id"
        const val EXTRA_SERVER_URL = "server_url"
        const val EXTRA_DEVICE_TOKEN = "device_token"
        @Volatile var active: ScreenCaptureService? = null
            private set
        @Volatile var signalSender: ((String, JSONObject) -> Unit)? = null
        @Volatile var onStopped: (() -> Unit)? = null
        private val factoryInitialized = java.util.concurrent.atomic.AtomicBoolean(false)
        private const val CHANNEL_ID = "screen_capture"
        private const val NOTIFICATION_ID = 4201
        private const val TAG = "ScreenCaptureService"
    }
}
