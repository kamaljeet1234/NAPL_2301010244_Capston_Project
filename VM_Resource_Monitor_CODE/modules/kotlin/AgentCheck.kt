// Simple Kotlin URL health-check example (Kotlin/JVM)
import java.net.URL
fun main(args: Array<String>) {
    val target = if (args.isNotEmpty()) args[0] else "http://localhost:9091/metrics"
    try {
        val body = URL(target).readText()
        println("Agent reachable; payload: $body")
    } catch (e: Exception) {
        println("Agent check failed: ${e.message}")
    }
}
