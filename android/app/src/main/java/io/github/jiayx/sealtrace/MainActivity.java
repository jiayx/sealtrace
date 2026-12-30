package io.github.jiayx.sealtrace;

import android.app.Activity;
import android.nfc.NfcAdapter;
import android.nfc.tech.IsoDep;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.WindowManager;
import android.widget.TextView;

import com.longbridge.nsh.NshHostReply;
import com.longbridge.nsh.NshView;
import io.github.jiayx.core.Core;
import io.github.jiayx.core.Scan;
import io.github.jiayx.core.Tag;

import java.io.IOException;
import java.util.Collections;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/** Only the NSH surface and OS services live here. */
public final class MainActivity extends Activity {
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newFixedThreadPool(2);
    private NshView app;
    private NfcAdapter adapter;
    private Session active;
    private Scan card;
    private boolean resumed;

    @Override protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        adapter = NfcAdapter.getDefaultAdapter(this);
        app = new NshView(this);
        app.setParams(Collections.singletonMap("platform", "android"));
        app.handle("scan", this::start);
        app.handle("cancel", (value, reply) -> {
            reset();
            reply.resolve(null);
        });
        app.handle("check", (value, reply) -> {
            Scan verified = card;
            if (verified == null) reply.reject("missing scan");
            else worker.execute(() -> reply.resolve(verified.check()));
        });
        app.handle("sources", (value, reply) -> worker.execute(() -> reply.resolve(Core.sources())));
        setContentView(app);
        if (!app.loadAssetBundle("nsh")) {
            TextView error = new TextView(this);
            error.setText("应用资源加载失败，请重新安装签迹。");
            setContentView(error);
        }
    }

    private void start(Object data, NshHostReply reply) {
        if (active != null || !resumed) { reply.resolve("busy"); return; }
        if (adapter == null) { reply.resolve("unsupported"); return; }
        if (!(data instanceof Map<?, ?> args)
                || !(args.get("number") instanceof String number)
                || !(args.get("birth") instanceof String birth)
                || !(args.get("expiry") instanceof String expiry)) {
            reply.resolve("invalidInput");
            return;
        }
        card = null;
        try {
            if (!adapter.isEnabled()) { reply.resolve("disabled"); return; }
            Session session = new Session(number, birth, expiry, reply);
            active = session;
            int flags = NfcAdapter.FLAG_READER_NFC_A | NfcAdapter.FLAG_READER_NFC_B
                      | NfcAdapter.FLAG_READER_SKIP_NDEF_CHECK;
            adapter.enableReaderMode(this, session, flags, null);
            ui.postDelayed(session.timeout, 60_000);
        } catch (RuntimeException unavailable) {
            if (active != null) active.finish("unsupported", null);
            else reply.resolve("unsupported");
        }
    }

    private final class Session implements NfcAdapter.ReaderCallback, Tag {
        final NshHostReply reply;
        final AtomicBoolean reading = new AtomicBoolean();
        final Runnable timeout = () -> finish("timeout", null);
        private final String number, birth, expiry;
        private volatile boolean closed;
        private volatile IsoDep channel;

        Session(String number, String birth, String expiry, NshHostReply reply) {
            this.number = number;
            this.birth = birth;
            this.expiry = expiry;
            this.reply = reply;
        }

        @Override public void onTagDiscovered(android.nfc.Tag tag) {
            // Android delivers reader callbacks on a Binder thread.
            if (closed || !reading.compareAndSet(false, true)) return;
            try (IsoDep iso = IsoDep.get(tag)) {
                if (iso == null) {
                    ui.post(() -> finish("notPassport", null));
                    return;
                }
                channel = iso;
                if (closed) return;
                iso.connect();
                iso.setTimeout(7_000);
                Scan result = Core.read(this, number, birth, expiry);
                ui.post(() -> finish(result.status(), result));
            } catch (IOException | RuntimeException lost) {
                ui.post(() -> finish("interrupted", null));
            } finally {
                channel = null;
            }
        }

        @Override public byte[] exchange(byte[] command) {
            IsoDep iso = channel;
            if (closed || iso == null) return null;
            try { return iso.transceive(command); }
            catch (IOException | RuntimeException lost) { return null; }
        }

        @Override public void progress(String stage) {
            ui.post(() -> {
                if (active == this) app.send("progress", stage);
            });
        }

        void finish(String code, Scan result) {
            if (active != this) return;
            active = null;
            closed = true;
            ui.removeCallbacks(timeout);
            IsoDep iso = channel;
            if (iso != null) {
                try { iso.close(); } catch (IOException | RuntimeException ignored) { }
            }
            try { adapter.disableReaderMode(MainActivity.this); }
            catch (RuntimeException ignored) { /* Adapter already shut down. */ }
            card = "ready".equals(code) ? result : null;
            reply.resolve(code);
        }
    }

    private void reset() {
        if (active != null) active.finish("cancelled", null);
        card = null;
    }

    @Override protected void onResume() {
        super.onResume();
        resumed = true;
    }

    @Override protected void onPause() {
        resumed = false;
        if (active != null) active.finish("cancelled", null);
        super.onPause();
    }

    @Override protected void onStop() {
        reset();
        app.send("clear", null);
        super.onStop();
    }

    @Override public void onBackPressed() {
        if (active != null) active.finish("cancelled", null);
        else if (!app.handleBack()) super.onBackPressed();
    }

    @Override protected void onDestroy() {
        reset();
        worker.shutdown();
        app.destroy();
        super.onDestroy();
    }
}
