package app.waymark.data

import java.net.ConnectException
import java.net.SocketException
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import javax.net.ssl.SSLException

fun Throwable.toUserMessage(authContext: Boolean = false): String = when {
    this is SecurityException ||
        (this is SocketException && (message?.contains("EACCES", true) == true || message?.contains("Permission denied", true) == true)) ->
        "Network access blocked — check GrapheneOS Network permission for Waymark."
    this is UnknownHostException -> "Server not found — check domain, DNS, or VPN."
    this is ConnectException -> "Could not connect to server."
    this is SocketTimeoutException -> "Connection timed out — server did not respond."
    this is SSLException -> "TLS/SSL error — verify your server certificate."
    this is ApiException -> when {
        authContext && statusCode == 401 -> "Invalid username or password."
        authContext && statusCode == 403 -> "Invalid or exhausted invite code."
        statusCode == 409 -> "Conflict — already exists."
        statusCode == 429 -> "Too many attempts — please wait a moment."
        statusCode == 401 -> "Session expired — please sign in again."
        else -> message ?: "Server error ($statusCode)"
    }
    this is IllegalArgumentException -> message?.takeIf { it.isNotBlank() } ?: "Invalid input — please check your values."
    this is IllegalStateException -> message?.takeIf { it.isNotBlank() } ?: "Operation unavailable."
    else -> message ?: "Unexpected error"
}
