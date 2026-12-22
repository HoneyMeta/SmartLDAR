package com.honeymeta.smartldar

import android.bluetooth.BluetoothManager
import android.bluetooth.BluetoothSocket
import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.os.Build
import android.os.Handler
import android.os.Looper
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodChannel
import java.io.IOException
import java.util.UUID
import java.util.concurrent.Executors

/**
 * Platform hooks used by the Dart side:
 *  - "smartldar/network" (bindWifi, unbind): the EXPEC 3100 hotspot has no internet, so Android
 *    keeps routing new sockets over mobile data. While the instrument is connected the app binds
 *    its sockets to the WiFi network.
 *  - "smartldar/network_events": true/false when the default network comes and goes, so the
 *    upload queue resumes as soon as the phone is back online.
 *  - "smartldar/device" (name): manufacturer and model for the device registration.
 *  - "smartldar/spp" (bonded, connect, write, close) and "smartldar/spp_data" (received bytes):
 *    one classic Bluetooth serial (SPP) link for the TVA2020 and phx42 (docs/instruments.md §5, §6).
 */
class MainActivity : FlutterActivity() {
    private var wifiCallback: ConnectivityManager.NetworkCallback? = null
    private var defaultCallback: ConnectivityManager.NetworkCallback? = null
    private val main = Handler(Looper.getMainLooper())
    private val sppUuid: UUID = UUID.fromString("00001101-0000-1000-8000-00805F9B34FB")
    private val sppIo = Executors.newSingleThreadExecutor()
    @Volatile private var spp: BluetoothSocket? = null
    @Volatile private var sppGen = 0
    private var sppSink: EventChannel.EventSink? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        val messenger = flutterEngine.dartExecutor.binaryMessenger
        MethodChannel(messenger, "smartldar/network").setMethodCallHandler { call, result ->
            when (call.method) {
                "bindWifi" -> bindWifi(result)
                "unbind" -> {
                    unbind()
                    result.success(true)
                }
                else -> result.notImplemented()
            }
        }
        MethodChannel(messenger, "smartldar/device").setMethodCallHandler { call, result ->
            when (call.method) {
                "name" -> result.success("${Build.MANUFACTURER} ${Build.MODEL}".trim())
                else -> result.notImplemented()
            }
        }
        MethodChannel(messenger, "smartldar/spp").setMethodCallHandler { call, result ->
            when (call.method) {
                "bonded" -> sppBonded(result)
                "connect" -> sppConnect(call.argument<String>("address") ?: "", result)
                "write" -> sppWrite(call.argument<ByteArray>("bytes") ?: ByteArray(0), result)
                "close" -> {
                    sppClose()
                    result.success(true)
                }
                else -> result.notImplemented()
            }
        }
        EventChannel(messenger, "smartldar/spp_data").setStreamHandler(object : EventChannel.StreamHandler {
            override fun onListen(arguments: Any?, events: EventChannel.EventSink) {
                sppSink = events
            }

            override fun onCancel(arguments: Any?) {
                sppSink = null
            }
        })
        EventChannel(messenger, "smartldar/network_events").setStreamHandler(object : EventChannel.StreamHandler {
            override fun onListen(arguments: Any?, events: EventChannel.EventSink) {
                stopNetworkEvents()
                val cb = object : ConnectivityManager.NetworkCallback() {
                    override fun onAvailable(network: Network) {
                        main.post { events.success(true) }
                    }

                    override fun onLost(network: Network) {
                        main.post { events.success(false) }
                    }
                }
                defaultCallback = cb
                val cm = connectivity()
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
                    cm.registerDefaultNetworkCallback(cb)
                } else {
                    cm.registerNetworkCallback(
                        NetworkRequest.Builder().addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET).build(), cb)
                }
            }

            override fun onCancel(arguments: Any?) = stopNetworkEvents()
        })
    }

    private fun connectivity(): ConnectivityManager =
        getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager

    private fun stopNetworkEvents() {
        defaultCallback?.let { cb -> runCatching { connectivity().unregisterNetworkCallback(cb) } }
        defaultCallback = null
    }

    private fun bindWifi(result: MethodChannel.Result) {
        unbind()
        val cm = connectivity()
        var answered = false
        val answer = { ok: Boolean ->
            main.post {
                if (!answered) {
                    answered = true
                    result.success(ok)
                }
            }
        }
        val cb = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) {
                answer(cm.bindProcessToNetwork(network))
            }

            override fun onLost(network: Network) {
                if (cm.boundNetworkForProcess == network) cm.bindProcessToNetwork(null)
            }
        }
        val request = NetworkRequest.Builder()
            .addTransportType(NetworkCapabilities.TRANSPORT_WIFI)
            .removeCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .build()
        wifiCallback = cb
        try {
            cm.requestNetwork(request, cb)
        } catch (e: RuntimeException) {
            wifiCallback = null
            answer(false)
            return
        }
        main.postDelayed({ answer(false) }, 5000)
    }

    private fun unbind() {
        val cm = connectivity()
        cm.bindProcessToNetwork(null)
        wifiCallback?.let { cb -> runCatching { cm.unregisterNetworkCallback(cb) } }
        wifiCallback = null
    }

    private fun bluetooth() = (getSystemService(Context.BLUETOOTH_SERVICE) as BluetoothManager?)?.adapter

    private fun sppBonded(result: MethodChannel.Result) {
        try {
            val a = bluetooth()
            if (a == null) {
                result.success(emptyList<Map<String, String>>())
                return
            }
            result.success(a.bondedDevices.map { mapOf("name" to (it.name ?: ""), "address" to it.address) })
        } catch (e: SecurityException) {
            result.error("permission", e.message, null)
        }
    }

    // Opens the socket on a background thread; the same thread then reads until the link drops.
    // A generation number keeps a stale reader from ending the stream of a newer link.
    private fun sppConnect(address: String, result: MethodChannel.Result) {
        sppClose()
        val gen = ++sppGen
        var answered = false
        val answer = { ok: Boolean, err: String? ->
            main.post {
                if (!answered) {
                    answered = true
                    if (ok) result.success(true) else result.error("connect", err, null)
                }
            }
        }
        Thread {
            val socket: BluetoothSocket
            try {
                val a = bluetooth() ?: throw IOException("no Bluetooth adapter")
                a.cancelDiscovery()
                socket = a.getRemoteDevice(address).createRfcommSocketToServiceRecord(sppUuid)
                socket.connect()
            } catch (e: Exception) {
                answer(false, e.message ?: e.javaClass.simpleName)
                return@Thread
            }
            if (gen != sppGen) {
                runCatching { socket.close() }
                answer(false, "superseded")
                return@Thread
            }
            spp = socket
            answer(true, null)
            val buf = ByteArray(1024)
            try {
                val input = socket.inputStream
                while (true) {
                    val n = input.read(buf)
                    if (n < 0) break
                    val chunk = buf.copyOf(n)
                    main.post { if (gen == sppGen) sppSink?.success(chunk) }
                }
            } catch (_: IOException) {
            }
            main.post { if (gen == sppGen) sppSink?.endOfStream() }
        }.start()
    }

    private fun sppWrite(bytes: ByteArray, result: MethodChannel.Result) {
        val s = spp
        if (s == null) {
            result.error("closed", "not connected", null)
            return
        }
        sppIo.execute {
            try {
                s.outputStream.write(bytes)
                s.outputStream.flush()
                main.post { result.success(true) }
            } catch (e: IOException) {
                main.post { result.error("write", e.message, null) }
            }
        }
    }

    private fun sppClose() {
        sppGen++
        val s = spp
        spp = null
        if (s != null) runCatching { s.close() }
    }

    override fun onDestroy() {
        sppClose()
        sppIo.shutdown()
        unbind()
        stopNetworkEvents()
        super.onDestroy()
    }
}
