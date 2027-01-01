package dev.mygo

import android.app.Activity
import android.app.Application
import android.nfc.NfcAdapter
import android.nfc.Tag
import android.nfc.tech.IsoDep
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.Base64
import android.view.WindowManager
import org.json.JSONObject
import java.util.concurrent.Executors

// Go owns the protocol and drives one APDU at a time. All mutable state
// and all replies live on the main thread. IsoDep I/O never blocks it.
class PassportPlugin : MyGoPlugin, Application.ActivityLifecycleCallbacks {
    private val main = Handler(Looper.getMainLooper())
    private val io = Executors.newSingleThreadExecutor()
    private var observing = false
    private class Session(val id: String, val activity: Activity, val adapter: NfcAdapter, var pending: PluginReply?) {
        var chip: IsoDep? = null
    }
    private var current: Session? = null

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        val id = args.optString("id")
        when (method) {
            "protect" -> {
                if (!observing) {
                    (PluginHost.context.applicationContext as Application).registerActivityLifecycleCallbacks(this)
                    observing = true
                }
                PluginHost.activity?.let { protect(it) }
                reply.success(null)
            }
            "open" -> open(id, reply)
            "exchange" -> {
                val s = current
                if (s == null || s.id != id || s.pending != null) {
                    reply.failure(PluginFailure("interrupted"))
                    return
                }
                val chip = s.chip
                val bytes = runCatching { Base64.decode(args.getString("data"), Base64.NO_WRAP) }.getOrNull()
                if (chip == null || bytes == null || bytes.size !in 4..chip.maxTransceiveLength) {
                    reply.failure(PluginFailure("interrupted"))
                    return
                }
                s.pending = reply
                io.execute {
                    val result = runCatching { chip.transceive(bytes) }.getOrNull()
                    main.post {
                        if (s !== current) return@post
                        if (result == null || result.size !in 2..65538) {
                            finish(s, "interrupted")
                        } else {
                            s.pending = null
                            reply.success(mapOf("data" to Base64.encodeToString(result, Base64.NO_WRAP)))
                        }
                    }
                }
            }
            "close" -> {
                current?.takeIf { it.id == id }?.let { finish(it, "cancelled") }
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod"))
        }
    }

    private fun open(id: String, reply: PluginReply) {
        val activity = PluginHost.activity
        val adapter = activity?.let { NfcAdapter.getDefaultAdapter(it) }
        when {
            activity == null || adapter == null -> reply.failure(PluginFailure("unsupported"))
            !adapter.isEnabled -> reply.failure(PluginFailure("disabled"))
            current != null -> reply.failure(PluginFailure("busy"))
            else -> {
                val s = Session(id, activity, adapter, reply)
                current = s
                val flags = NfcAdapter.FLAG_READER_NFC_A or NfcAdapter.FLAG_READER_NFC_B or
                    NfcAdapter.FLAG_READER_SKIP_NDEF_CHECK
                try {
                    adapter.enableReaderMode(activity, { tag -> main.post { connect(s, tag) } }, flags, null)
                } catch (_: Exception) {
                    finish(s, "unsupported")
                }
            }
        }
    }

    private fun connect(s: Session, tag: Tag) {
        if (s !== current || s.chip != null) return
        val chip = IsoDep.get(tag) ?: return finish(s, "notPassport")
        s.chip = chip
        io.execute {
            val ok = runCatching { chip.connect(); chip.timeout = 7000 }.isSuccess
            main.post {
                if (s !== current) {
                    io.execute { runCatching { chip.close() } }
                } else if (!ok) {
                    finish(s, "interrupted")
                } else {
                    val reply = s.pending
                    s.pending = null
                    reply?.success(null)
                }
            }
        }
    }

    private fun finish(s: Session, reason: String) {
        if (s !== current) return
        current = null
        runCatching { s.adapter.disableReaderMode(s.activity) }
        // Closing from a different thread interrupts a blocked transceive.
        s.chip?.let { chip -> Thread { runCatching { chip.close() } }.start() }
        s.pending?.failure(PluginFailure(reason))
        s.pending = null
    }

    private fun protect(activity: Activity) {
        activity.window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
    }
    override fun onActivityCreated(a: Activity, state: Bundle?) = protect(a)
    override fun onActivityResumed(a: Activity) = protect(a)
    override fun onActivityPaused(a: Activity) {
        current?.takeIf { it.activity === a }?.let { finish(it, "cancelled") }
    }
    override fun onActivityStarted(a: Activity) {}
    override fun onActivityStopped(a: Activity) {}
    override fun onActivitySaveInstanceState(a: Activity, state: Bundle) {}
    override fun onActivityDestroyed(a: Activity) {}
}
