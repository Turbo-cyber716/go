package com.turbocyber.tclremotecare

import android.app.Activity
import android.app.AlertDialog
import android.os.Bundle
import android.media.projection.MediaProjectionManager
import android.os.Handler
import android.os.Looper
import android.content.Intent
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.json.JSONObject
import java.util.UUID
import java.util.concurrent.TimeUnit

class MainActivity : Activity() {
    private val http = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS).readTimeout(15, TimeUnit.SECONDS).build()
    private lateinit var serverInput: EditText
    private lateinit var enrollmentInput: EditText
    private lateinit var nameInput: EditText
    private lateinit var statusText: TextView
    private lateinit var pairingText: TextView
    private lateinit var logText: TextView
    private var socket: WebSocket? = null
    private val reconnectHandler = Handler(Looper.getMainLooper())
    private var reconnectEnabled = false
    private var reconnectAttempt = 0
    private var connectionGeneration = 0
    private var activeControlSessionId: String? = null
    private var pendingCaptureSessionId: String? = null
    private var screenCaptureActive = false
    private val reconnectTask = Runnable { openSocket(connectionGeneration) }
    private val prefs by lazy {
        val masterKey = MasterKey.Builder(this).setKeyScheme(MasterKey.KeyScheme.AES256_GCM).build()
        EncryptedSharedPreferences.create(this, "device_secure_store", masterKey,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        buildUi()
        serverInput.setText(prefs.getString("server_url", "https://your-domain.example") ?: "")
        nameInput.setText(prefs.getString("device_name", android.os.Build.MODEL) ?: android.os.Build.MODEL)
        if (prefs.contains("device_token")) {
            statusText.text = "设备已注册。可生成配对码并连接服务端。"
            enrollmentInput.visibility = View.GONE
        }
    }

    private fun buildUi() {
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(36, 28, 36, 28)
            setBackgroundColor(0xFF101722.toInt())
        }
        fun field(hint: String, secret: Boolean = false) = EditText(this).apply {
            this.hint = hint
            textSize = 18f
            setSingleLine(true)
            if (secret) inputType = android.text.InputType.TYPE_CLASS_TEXT or android.text.InputType.TYPE_TEXT_VARIATION_PASSWORD
            setTextColor(0xFFFFFFFF.toInt())
            setHintTextColor(0xFF9AA8BA.toInt())
            setPadding(16, 12, 16, 12)
        }
        root.addView(TextView(this).apply {
            text = "TCL Remote Care"
            textSize = 28f
            setTextColor(0xFFFFFFFF.toInt())
        })
        root.addView(TextView(this).apply {
            text = "设备注册与配对"
            textSize = 16f
            setTextColor(0xFF9AA8BA.toInt())
        })
        serverInput = field("服务端地址，例如 https://remote.example")
        enrollmentInput = field("一次性设备注册码", true)
        nameInput = field("电视名称")
        listOf(serverInput, enrollmentInput, nameInput).forEach { root.addView(it, matchWidth()) }
        root.addView(actionButton("注册设备") { registerDevice() })
        root.addView(actionButton("生成 6 位配对码") { createPairingCode() })
        root.addView(actionButton("连接服务端") { connectSocket() })
        root.addView(actionButton("开始屏幕共享（需电视系统授权）") { requestScreenCapture() })
        root.addView(actionButton("停止屏幕共享") { stopScreenCapture() })
        root.addView(actionButton("开启遥控辅助权限") { startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)) })
        pairingText = TextView(this).apply {
            textSize = 30f
            gravity = Gravity.CENTER
            setTextColor(0xFF8EAEFF.toInt())
            setPadding(8, 20, 8, 20)
        }
        root.addView(pairingText, matchWidth())
        statusText = TextView(this).apply {
            text = "请输入服务端地址。首次注册需要管理员生成的一次性设备注册码（30 分钟有效）。"
            textSize = 16f
            setTextColor(0xFFE2E8F0.toInt())
            setPadding(8, 12, 8, 12)
        }
        root.addView(statusText, matchWidth())
        logText = TextView(this).apply {
            textSize = 13f
            setTextColor(0xFF9AA8BA.toInt())
        }
        val scroll = ScrollView(this).apply { addView(logText) }
        root.addView(scroll, LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f))
        setContentView(root)
    }

    private fun matchWidth() = LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT).apply { topMargin = 10 }
    private fun actionButton(label: String, action: () -> Unit) = Button(this).apply {
        text = label
        textSize = 17f
        isFocusable = true
        setOnClickListener { action() }
    }

    private fun baseUrl(): String = serverInput.text.toString().trim().trimEnd('/')

    private fun registerDevice() {
        val base = baseUrl()
        val bootstrap = enrollmentInput.text.toString().trim()
        if (!base.startsWith("https://") && !base.startsWith("http://")) {
            statusText.text = "服务端地址格式错误。"
            return
        }
        if (bootstrap.isBlank()) {
            statusText.text = "请填写一次性设备注册码。"
            return
        }
        val uuid = prefs.getString("device_uuid", null) ?: UUID.randomUUID().toString().also { prefs.edit().putString("device_uuid", it).apply() }
        val body = JSONObject().apply {
            put("device_uuid", uuid)
            put("device_name", nameInput.text.toString().ifBlank { android.os.Build.MODEL })
            put("manufacturer", android.os.Build.MANUFACTURER)
            put("model", android.os.Build.MODEL)
            put("android_version", android.os.Build.VERSION.RELEASE)
            put("app_version", BuildConfig.VERSION_NAME)
        }
        val request = Request.Builder().url("$base/api/v1/tv/register")
            .header("X-Device-Enrollment-Code", bootstrap)
            .post(body.toString().toRequestBody("application/json".toMediaType())).build()
        statusText.text = "正在注册设备…"
        Thread {
            try {
                http.newCall(request).execute().use { response ->
                    val data = JSONObject(response.body?.string().orEmpty())
                    if (!response.isSuccessful) throw IllegalStateException(data.optString("error", "HTTP ${response.code}"))
                    prefs.edit().putString("server_url", base).putString("device_name", nameInput.text.toString())
                        .putString("device_token", data.getString("device_token")).putLong("device_id", data.getLong("device_id")).apply()
                    runOnUiThread {
                        enrollmentInput.visibility = View.GONE
                        statusText.text = "设备注册成功。设备 ID：${data.getLong("device_id")}"
                        appendLog("设备凭证已加密保存。")
                    }
                }
            } catch (error: Exception) {
                runOnUiThread { statusText.text = "注册失败：${error.message}" }
            }
        }.start()
    }

    private fun createPairingCode() {
        val token = prefs.getString("device_token", null)
        if (token.isNullOrBlank()) {
            statusText.text = "请先完成设备注册。"
            return
        }
        val request = Request.Builder().url("${baseUrl()}/api/v1/tv/pairing-code")
            .header("Authorization", "Bearer $token").post("{}".toRequestBody("application/json".toMediaType())).build()
        Thread {
            try {
                http.newCall(request).execute().use { response ->
                    val data = JSONObject(response.body?.string().orEmpty())
                    if (!response.isSuccessful) throw IllegalStateException(data.optString("error", "HTTP ${response.code}"))
                    runOnUiThread {
                        pairingText.text = data.getString("pairing_code")
                        statusText.text = "配对码有效期 5 分钟。请在网页端登录后输入此配对码。"
                    }
                }
            } catch (error: Exception) { runOnUiThread { statusText.text = "生成配对码失败：${error.message}" } }
        }.start()
    }

    private fun requestScreenCapture() {
        val sessionId = activeControlSessionId
        if (sessionId.isNullOrBlank()) {
            statusText.text = "请先连接服务端，并在电视上批准网页端的控制请求。"
            return
        }
        if (screenCaptureActive || pendingCaptureSessionId != null) {
            statusText.text = if (screenCaptureActive) "屏幕共享已经开启。" else "系统授权窗口已打开，请先完成当前操作。"
            return
        }
        pendingCaptureSessionId = sessionId
        val manager = getSystemService(MEDIA_PROJECTION_SERVICE) as MediaProjectionManager
        statusText.text = "请在 Android 系统弹窗中确认屏幕录制授权。未确认不会开始采集。"
        startActivityForResult(manager.createScreenCaptureIntent(), SCREEN_CAPTURE_REQUEST)
    }

    @Deprecated("Deprecated in Android API; retained for broad TV compatibility")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != SCREEN_CAPTURE_REQUEST) return
        val sessionId = pendingCaptureSessionId
        pendingCaptureSessionId = null
        if (resultCode != Activity.RESULT_OK || data == null || sessionId.isNullOrBlank()) {
            statusText.text = "屏幕共享未获授权，未启动采集。"
            return
        }
        if (sessionId != activeControlSessionId) {
            statusText.text = "控制会话已变化，取消本次屏幕共享。"
            return
        }
        val serviceIntent = Intent(this, ScreenCaptureService::class.java)
            .putExtra(ScreenCaptureService.EXTRA_RESULT_CODE, resultCode)
            .putExtra(ScreenCaptureService.EXTRA_RESULT_DATA, data)
            .putExtra(ScreenCaptureService.EXTRA_SESSION_ID, sessionId)
            .putExtra(ScreenCaptureService.EXTRA_SERVER_URL, prefs.getString("server_url", baseUrl()) ?: baseUrl())
            .putExtra(ScreenCaptureService.EXTRA_DEVICE_TOKEN, prefs.getString("device_token", "") ?: "")
        try {
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
                startForegroundService(serviceIntent)
            } else {
                startService(serviceIntent)
            }
            screenCaptureActive = true
            statusText.text = "屏幕采集服务已启动，等待网页端发起 WebRTC 视频连接。可随时停止共享。"
            appendLog("MediaProjection 已获系统授权并启动前台采集服务。")
        } catch (error: Exception) {
            screenCaptureActive = false
            statusText.text = "无法启动屏幕采集：${error.message}"
        }
    }

    private fun stopScreenCapture() {
        val currentSessionId = activeControlSessionId
        if (!currentSessionId.isNullOrBlank()) {
            socket?.send(JSONObject().put("type", "webrtc.signal").put("session_id", currentSessionId)
                .put("signal_type", "end").put("payload", JSONObject().put("reason", "tv_user_stopped")).toString())
        }
        stopService(Intent(this, ScreenCaptureService::class.java))
        ScreenCaptureService.signalSender = null
        screenCaptureActive = false
        pendingCaptureSessionId = null
        appendLog("已请求停止屏幕共享。")
        statusText.text = "屏幕共享已停止。"
    }

    private fun connectSocket() {
        val token = prefs.getString("device_token", null)
        if (token.isNullOrBlank()) {
            statusText.text = "请先完成设备注册。"
            return
        }
        val base = baseUrl()
        if (!base.startsWith("https://") && !base.startsWith("http://")) {
            statusText.text = "服务端地址格式错误。"
            return
        }
        prefs.edit().putString("server_url", base).apply()
        reconnectEnabled = true
        reconnectAttempt = 0
        connectionGeneration++
        reconnectHandler.removeCallbacks(reconnectTask)
        socket?.close(1000, "replace connection")
        openSocket(connectionGeneration)
    }

    private fun openSocket(generation: Int) {
        if (!reconnectEnabled || isFinishing || generation != connectionGeneration) return
        val token = prefs.getString("device_token", null)
        val base = prefs.getString("server_url", null)?.trimEnd('/')
        if (token.isNullOrBlank() || base.isNullOrBlank()) return
        val wsUrl = base.replaceFirst("https://", "wss://").replaceFirst("http://", "ws://") + "/api/v1/ws"
        val request = Request.Builder().url(wsUrl).header("Authorization", "Bearer $token").build()
        runOnUiThread { statusText.text = if (reconnectAttempt == 0) "正在连接服务端…" else "正在重新连接（第 ${reconnectAttempt} 次）…" }
        socket = http.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                if (generation != connectionGeneration || !reconnectEnabled) {
                    webSocket.close(1000, "stale connection")
                    return
                }
                reconnectAttempt = 0
                reconnectHandler.removeCallbacks(reconnectTask)
                ScreenCaptureService.onStopped = {
                    runOnUiThread {
                        screenCaptureActive = false
                        statusText.text = "屏幕共享已停止。"
                    }
                }
                ScreenCaptureService.signalSender = { signalType, payload ->
                    val currentSessionId = activeControlSessionId
                    if (!currentSessionId.isNullOrBlank()) {
                        webSocket.send(JSONObject().put("type", "webrtc.signal").put("session_id", currentSessionId)
                            .put("signal_type", signalType).put("payload", payload).toString())
                    }
                }
                runOnUiThread { statusText.text = "服务端已连接，断线后将自动重连。" }
                webSocket.send(JSONObject().put("type", "tv.ready").toString())
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                try {
                    val message = JSONObject(text)
                    when (message.optString("type")) {
                        "session.requested" -> {
                            val sessionId = message.optString("session_id")
                            runOnUiThread {
                                AlertDialog.Builder(this@MainActivity)
                                    .setTitle("远程控制请求")
                                    .setMessage("有人请求控制这台电视。只有你确认后，网页端才能发送遥控指令。")
                                    .setCancelable(false)
                                    .setPositiveButton("允许本次控制") { _, _ ->
                                        activeControlSessionId = sessionId
                                        webSocket.send(JSONObject().put("type", "session.response").put("session_id", sessionId).put("approved", true).toString())
                                        statusText.text = "已授权远程控制。你可以随时结束应用连接。"
                                        appendLog("已批准控制会话：$sessionId")
                                    }
                                    .setNegativeButton("拒绝") { _, _ ->
                                        activeControlSessionId = null
                                        webSocket.send(JSONObject().put("type", "session.response").put("session_id", sessionId).put("approved", false).toString())
                                        appendLog("已拒绝控制请求：$sessionId")
                                    }
                                    .show()
                            }
                        }
                        "webrtc.signal" -> {
                            ScreenCaptureService.active?.handleSignal(message.optString("signal_type"), message.optJSONObject("payload"))
                        }
                        "session.ended" -> {
                            activeControlSessionId = null
                            runOnUiThread {
                                stopScreenCapture()
                                statusText.text = "远程控制会话已结束，屏幕共享已停止。"
                            }
                        }
                        "remote.command" -> {
                            val commandId = message.optString("command_id")
                            val commandSessionId = message.optString("session_id")
                            val command = message.optString("command")
                            val executed = !commandSessionId.isBlank() &&
                                commandSessionId == activeControlSessionId &&
                                RemoteAccessibilityService.active?.execute(command) == true
                            val ackStatus = if (executed) "executed" else "unsupported_or_permission_disabled"
                            runOnUiThread { appendLog("遥控指令：$command，结果：$ackStatus") }
                            webSocket.send(JSONObject().put("type", "command.ack").put("command_id", commandId).put("status", ackStatus).toString())
                        }
                    }
                } catch (_: Exception) { }
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                if (generation != connectionGeneration || !reconnectEnabled) return
                activeControlSessionId = null
                ScreenCaptureService.signalSender = null
                runOnUiThread {
                    stopScreenCapture()
                    statusText.text = "连接中断：${t.message ?: "网络异常"}"
                }
                scheduleReconnect(generation)
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                if (generation != connectionGeneration || !reconnectEnabled) return
                activeControlSessionId = null
                ScreenCaptureService.signalSender = null
                runOnUiThread {
                    stopScreenCapture()
                    statusText.text = "连接已断开，准备自动重连…"
                }
                scheduleReconnect(generation)
            }
        })
    }

    private fun scheduleReconnect(generation: Int) {
        if (!reconnectEnabled || isFinishing || generation != connectionGeneration) return
        reconnectHandler.removeCallbacks(reconnectTask)
        reconnectAttempt++
        val delaySeconds = (1L shl reconnectAttempt.coerceAtMost(6)).coerceAtMost(60L)
        runOnUiThread {
            statusText.text = "连接已断开，${delaySeconds} 秒后自动重连…"
        }
        reconnectHandler.postDelayed(reconnectTask, delaySeconds * 1000L)
    }

    private fun stopSocket() {
        reconnectEnabled = false
        connectionGeneration++
        reconnectHandler.removeCallbacks(reconnectTask)
        activeControlSessionId = null
        socket?.close(1000, "user stopped")
        socket = null
    }

    companion object { private const val SCREEN_CAPTURE_REQUEST = 7301 }

    private fun appendLog(line: String) {
        logText.text = "$line\n" + logText.text
    }

    override fun onDestroy() {
        stopScreenCapture()
        ScreenCaptureService.onStopped = null
        stopSocket()
        http.dispatcher.executorService.shutdown()
        super.onDestroy()
    }
}
