package dev.ph5ve.app

import android.app.Activity
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.view.Gravity
import android.view.ViewGroup
import android.widget.Button
import android.widget.CheckBox
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import java.net.Inet4Address
import java.net.NetworkInterface
import java.util.Collections

/**
 * Tela única do instalador: mostra o IP do telemóvel, deixa escolher o modo
 * (offline ou firewall), arranca o core em foregound service e abre o painel.
 */
class MainActivity : Activity() {

    private lateinit var ipText: TextView
    private lateinit var modeText: TextView
    private lateinit var openPanel: Button

    private val cyan = Color.parseColor("#21d9f3")
    private val pink = Color.parseColor("#ff2d91")
    private val bg = Color.parseColor("#070b16")
    private val text = Color.parseColor("#eaf3ff")
    private val muted = Color.parseColor("#8190aa")

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val col = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(bg)
            setPadding(dp(18), dp(22), dp(18), dp(22))
        }

        col.addView(label("Ph5ve", 26f, cyan, true))
        col.addView(label("Installer offline + firewall para PS5", 14f, muted, false))

        col.addView(label("IP para a PS5", 12f, muted, true).apply { setPadding(0, dp(18), 0, 0) })
        ipText = label("…", 32f, text, true)
        col.addView(ipText)
        col.addView(label("Na PS5: Definições > Rede > Configurar ligação > DNS primário = este IP, secundário vazio > depois Definições > Guia do Utilizador.", 13f, muted, false))

        val rootDetected = hasRoot()
        col.addView(label(
            if (rootDetected) "Root detetado: o DNS 53 e o HTTPS 443 são usados diretamente."
            else "Sem root: o jailbreak fica em https://IP:8443/ (abre esse endereço no browser da PS5). Para o DNS 53/443 usa o painel e exporta o firewall para o router.",
            13f, if (rootDetected) Color.parseColor("#64f5a6") else Color.parseColor("#ffc857"), true
        ).apply { setPadding(0, dp(12), 0, 0) })

        val firewall = CheckBox(this).apply {
            setTextColor(text)
            text = "Modo firewall (manter internet, só bloquear atualizações)"
            setPadding(0, dp(14), 0, 0)
        }
        col.addView(firewall)

        val start = button("Iniciar", cyan) {
            val ip = lanIp()
            val mode = if (firewall.isChecked) "firewall" else "offline"
            val dnsPort = if (rootDetected) 53 else 5353
            val httpsPort = if (rootDetected) 443 else 8443
            val httpPort = if (rootDetected) 80 else 0
            val args = "-mode $mode -ip $ip -dns-port $dnsPort -https-port $httpsPort -http-port $httpPort -admin-port 8080"
            val i = Intent(this@MainActivity, CoreService::class.java)
                .setAction(CoreService.ACTION_START)
                .putExtra(CoreService.EXTRA_ARGS, args)
                .putExtra(CoreService.EXTRA_ROOT, rootDetected)
            startForegroundService(i)
            modeText.text = "A arrancar: $args"
        }
        col.addView(start)

        openPanel = button("Abrir painel", pink) {
            startActivity(Intent(Intent.ACTION_VIEW, Uri.parse("http://127.0.0.1:8080/")))
        }
        col.addView(openPanel)

        col.addView(button("Parar", Color.parseColor("#ff557d")) {
            startService(Intent(this@MainActivity, CoreService::class.java).setAction(CoreService.ACTION_STOP))
            modeText.text = "Parado."
        })

        col.addView(label("Jailbreak direto (sem DNS): abre na PS5 o browser em https://<IP>:443/ ou :8443/ conforme o modo acima.", 13f, muted, false).apply { setPadding(0, dp(12), 0, 0) })
        modeText = label("Pronto.", 13f, text, true).apply { setPadding(0, dp(10), 0, 0) }
        col.addView(modeText)

        val scroll = ScrollView(this).apply { addView(col) }
        setContentView(scroll)

        ipText.text = lanIp()
        ipText.setOnLongClickListener { ipText.text = lanIp(); true }
    }

    private fun label(s: String, size: Float, color: Int, bold: Boolean): TextView {
        return TextView(this).apply {
            text = s
            textSize = size
            setTextColor(color)
            if (bold) setTypeface(typeface, android.graphics.Typeface.BOLD)
            setLineSpacing(0f, 1.15f)
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT
            ).apply { topMargin = dp(4) }
        }
    }

    private fun button(s: String, accent: Int, onClick: () -> Unit): Button {
        return Button(this).apply {
            text = s
            textSize = 16f
            setTextColor(accent)
            setBackgroundColor(Color.parseColor("#102438"))
            setOnClickListener { onClick() }
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, dp(52)
            ).apply { topMargin = dp(12) }
        }
    }

    private fun dp(v: Int): Int = (v * resources.displayMetrics.density).toInt()

    private fun hasRoot(): Boolean {
        return try {
            val p = ProcessBuilder("sh", "-c", "command -v su >/dev/null 2>&1 && su -c id 2>/dev/null | grep -q 'uid=0'").start()
            p.waitFor() == 0
        } catch (_: Exception) {
            false
        }
    }

    /** Best non-loopback IPv4 (hotspot/AP interfaces are preferred). */
    private fun lanIp(): String {
        var best = "127.0.0.1"
        var bestScore = -1
        try {
            for (nif in Collections.list(NetworkInterface.getNetworkInterfaces())) {
                if (!nif.isUp || nif.isLoopback) continue
                val name = nif.name.lowercase()
                for (addr in nif.inetAddresses) {
                    if (addr !is Inet4Address || addr.isLoopbackAddress || addr.isLinkLocalAddress) continue
                    var score = 0
                    if (name.startsWith("swlan") || name.startsWith("softap") || name.startsWith("ap") ||
                        name.startsWith("wlan1") || name.startsWith("wlan2") || name.startsWith("tether")) score += 100
                    val b = addr.address
                    if (b[3].toInt() == 1) score += 50
                    if (b[0].toInt() == 192.toByte().toInt() && b[1].toInt() == 168) score += 40 else score += 10
                    if (score > bestScore) {
                        bestScore = score
                        best = addr.hostAddress ?: best
                    }
                }
            }
        } catch (_: Exception) {
        }
        return best
    }

    private fun startForegroundService(i: Intent) {
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
            startForegroundService(i)
        } else {
            startService(i)
        }
    }
}
