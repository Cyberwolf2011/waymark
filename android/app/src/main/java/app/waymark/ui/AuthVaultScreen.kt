package app.waymark.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.widget.Toast
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import app.waymark.crypto.VaultCrypto
import app.waymark.data.WaymarkRepository
import app.waymark.data.toUserMessage
import kotlinx.coroutines.launch

@Composable
fun AuthScreen(repository: WaymarkRepository) {
    val scope = rememberCoroutineScope()
    var isRegister by remember { mutableStateOf(false) }
    var serverUrl by remember { mutableStateOf(repository.prefs.lastServerUrl().ifBlank { "https://" }) }
    var username by remember { mutableStateOf("") }
    var displayName by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var showPassword by remember { mutableStateOf(false) }
    var inviteCode by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var testing by remember { mutableStateOf(false) }
    var okMsg by remember { mutableStateOf<String?>(null) }
    var errMsg by remember { mutableStateOf<String?>(null) }

    Scaffold { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp, vertical = 32.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center
        ) {
            Box(
                modifier = Modifier
                    .size(64.dp)
                    .clip(RoundedCornerShape(18.dp))
                    .background(MaterialTheme.colorScheme.primaryContainer),
                contentAlignment = Alignment.Center
            ) {
                Icon(Icons.Filled.LocationOn, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(34.dp))
            }
            Spacer(Modifier.height(14.dp))
            Text("Waymark", style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
            Text(
                "Zero-knowledge E2EE location timeline",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )

            Spacer(Modifier.height(22.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                FilterChip(selected = !isRegister, onClick = { isRegister = false; errMsg = null }, label = { Text("Sign In") })
                FilterChip(selected = isRegister, onClick = { isRegister = true; errMsg = null }, label = { Text("Register (Invite)") })
            }
            Spacer(Modifier.height(18.dp))

            OutlinedTextField(
                value = serverUrl,
                onValueChange = { serverUrl = it; okMsg = null },
                label = { Text("Server URL (e.g. https://waymark.example.com)") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                trailingIcon = {
                    TextButton(
                        enabled = !testing && !busy,
                        onClick = {
                            errMsg = null; okMsg = null
                            testing = true
                            scope.launch {
                                try {
                                    val v = repository.testServer(serverUrl)
                                    okMsg = "Server reachable (v$v)"
                                } catch (e: Exception) {
                                    errMsg = e.toUserMessage()
                                } finally {
                                    testing = false
                                }
                            }
                        }
                    ) {
                        if (testing) CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp) else Text("Test")
                    }
                },
                modifier = Modifier.fillMaxWidth()
            )
            if (okMsg != null) {
                Spacer(Modifier.height(6.dp))
                Text(okMsg!!, color = MaterialTheme.colorScheme.secondary, style = MaterialTheme.typography.labelMedium, modifier = Modifier.fillMaxWidth())
            }
            Spacer(Modifier.height(12.dp))
            OutlinedTextField(value = username, onValueChange = { username = it }, label = { Text("Username") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            Spacer(Modifier.height(12.dp))
            if (isRegister) {
                OutlinedTextField(value = displayName, onValueChange = { displayName = it }, label = { Text("Display Name (optional)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                Spacer(Modifier.height(12.dp))
            }
            OutlinedTextField(
                value = password,
                onValueChange = { password = it },
                label = { Text("Password (min. 8 characters)") },
                singleLine = true,
                visualTransformation = if (showPassword) VisualTransformation.None else PasswordVisualTransformation(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                trailingIcon = {
                    TextButton(onClick = { showPassword = !showPassword }) { Text(if (showPassword) "Hide" else "Show") }
                },
                modifier = Modifier.fillMaxWidth()
            )
            if (isRegister) {
                Spacer(Modifier.height(12.dp))
                OutlinedTextField(value = inviteCode, onValueChange = { inviteCode = it }, label = { Text("Invite Code (WMK-XXXX-XXXX)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            }
            if (errMsg != null) {
                Spacer(Modifier.height(12.dp))
                Surface(color = MaterialTheme.colorScheme.error.copy(alpha = 0.14f), shape = MaterialTheme.shapes.small, modifier = Modifier.fillMaxWidth()) {
                    Text(errMsg!!, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(12.dp))
                }
            }
            Spacer(Modifier.height(20.dp))
            Button(
                enabled = !busy,
                onClick = {
                    errMsg = null
                    val cleanUrl = serverUrl.trim()
                    if (cleanUrl.isBlank() || cleanUrl.equals("https://", true) || cleanUrl.equals("http://", true)) {
                        errMsg = "Please enter your server URL (e.g. https://waymark.example.com)."
                        return@Button
                    }
                    if (username.trim().length < 3) {
                        errMsg = "Username must be at least 3 characters."
                        return@Button
                    }
                    if (password.length < 8) {
                        errMsg = "Password must be at least 8 characters."
                        return@Button
                    }
                    if (isRegister && inviteCode.trim().isBlank()) {
                        errMsg = "Invite code is required to register."
                        return@Button
                    }
                    busy = true
                    scope.launch {
                        try {
                            if (isRegister) repository.register(cleanUrl, username, displayName, password, inviteCode)
                            else repository.login(cleanUrl, username, password)
                        } catch (e: Exception) {
                            errMsg = e.toUserMessage(authContext = true)
                        } finally {
                            busy = false
                        }
                    }
                },
                modifier = Modifier.fillMaxWidth().height(50.dp)
            ) {
                if (busy) CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onPrimary)
                else Text(if (isRegister) "Create Account" else "Sign In")
            }
        }
    }
}

@Composable
fun VaultSetupScreen(repository: WaymarkRepository) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val vaultMeta by repository.vaultMeta.collectAsState()
    var checking by remember { mutableStateOf(true) }
    var loadError by remember { mutableStateOf<String?>(null) }
    var pass by remember { mutableStateOf("") }
    var confirm by remember { mutableStateOf("") }
    var showPass by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }
    var err by remember { mutableStateOf<String?>(null) }

    fun loadMeta() {
        checking = true
        loadError = null
        scope.launch {
            try {
                repository.refreshVaultMeta()
            } catch (e: Exception) {
                loadError = e.toUserMessage()
            } finally {
                checking = false
            }
        }
    }

    LaunchedEffect(Unit) {
        if (vaultMeta != null) {
            checking = false
        } else {
            loadMeta()
        }
    }

    val isCreate = vaultMeta == null

    Scaffold { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp, vertical = 32.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center
        ) {
            Icon(Icons.Filled.Lock, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(44.dp))
            Spacer(Modifier.height(12.dp))
            Text(
                text = when {
                    checking -> "Checking E2EE Vault…"
                    loadError != null -> "Cannot Reach Server"
                    isCreate -> "Create E2EE Vault"
                    else -> "Unlock E2EE Vault"
                },
                style = MaterialTheme.typography.headlineSmall,
                fontWeight = FontWeight.Bold
            )
            Spacer(Modifier.height(6.dp))
            Text(
                text = when {
                    checking -> "Fetching your encrypted vault salt from your server…"
                    loadError != null -> "Unable to verify whether your vault is already initialized. Check your network connection and retry."
                    isCreate -> "Your coordinates are encrypted on-device with AES-256-GCM before leaving your phone. Use the same passphrase on your browser map."
                    else -> "Enter your Vault Passphrase to decrypt your timeline locally and derive the hardware-protected background key."
                },
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )

            if (checking) {
                Spacer(Modifier.height(24.dp))
                CircularProgressIndicator()
            } else if (loadError != null) {
                Spacer(Modifier.height(16.dp))
                Surface(color = MaterialTheme.colorScheme.error.copy(alpha = 0.14f), shape = MaterialTheme.shapes.small, modifier = Modifier.fillMaxWidth()) {
                    Text(loadError!!, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(12.dp))
                }
                Spacer(Modifier.height(16.dp))
                Button(onClick = { loadMeta() }, modifier = Modifier.fillMaxWidth().height(50.dp)) {
                    Text("Retry")
                }
                Spacer(Modifier.height(8.dp))
                TextButton(onClick = { repository.logout() }) { Text("Sign Out") }
            } else {
                Spacer(Modifier.height(20.dp))
                OutlinedTextField(
                    value = pass,
                    onValueChange = { pass = it; err = null },
                    label = { Text("Vault Passphrase (min. 8 chars)") },
                    singleLine = true,
                    visualTransformation = if (showPass) VisualTransformation.None else PasswordVisualTransformation(),
                    trailingIcon = {
                        TextButton(onClick = { showPass = !showPass }) { Text(if (showPass) "Hide" else "Show") }
                    },
                    modifier = Modifier.fillMaxWidth()
                )
                if (pass.isNotEmpty() && pass.length < 8) {
                    Spacer(Modifier.height(4.dp))
                    Text("Passphrase must be at least 8 characters.", color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.labelSmall, modifier = Modifier.fillMaxWidth())
                }
                if (isCreate) {
                    Spacer(Modifier.height(12.dp))
                    OutlinedTextField(
                        value = confirm,
                        onValueChange = { confirm = it; err = null },
                        label = { Text("Confirm Passphrase") },
                        singleLine = true,
                        visualTransformation = if (showPass) VisualTransformation.None else PasswordVisualTransformation(),
                        modifier = Modifier.fillMaxWidth()
                    )
                    if (confirm.isNotEmpty() && pass != confirm) {
                        Spacer(Modifier.height(4.dp))
                        Text("Passphrases do not match.", color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.labelSmall, modifier = Modifier.fillMaxWidth())
                    }
                    Spacer(Modifier.height(10.dp))
                    OutlinedButton(
                        onClick = {
                            val generated = VaultCrypto.generateRecoveryPassphrase()
                            pass = generated
                            confirm = generated
                            val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                            cm.setPrimaryClip(ClipData.newPlainText("Waymark Vault Passphrase", generated))
                            Toast.makeText(context, "Generated & copied recovery key!", Toast.LENGTH_LONG).show()
                        },
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Text("Generate Strong Passphrase")
                    }
                    if (pass.startsWith("WMK-")) {
                        Spacer(Modifier.height(6.dp))
                        Text(pass, fontFamily = FontFamily.Monospace, color = MaterialTheme.colorScheme.secondary, style = MaterialTheme.typography.bodySmall)
                    }
                }
                if (err != null) {
                    Spacer(Modifier.height(12.dp))
                    Surface(color = MaterialTheme.colorScheme.error.copy(alpha = 0.14f), shape = MaterialTheme.shapes.small, modifier = Modifier.fillMaxWidth()) {
                        Text(err!!, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(12.dp))
                    }
                }
                Spacer(Modifier.height(18.dp))
                Button(
                    enabled = !busy && pass.length >= 8 && (!isCreate || pass == confirm),
                    onClick = {
                        err = null; busy = true
                        scope.launch {
                            try {
                                if (isCreate) repository.createVault(pass)
                                else repository.unlockVault(pass)
                            } catch (e: Exception) {
                                err = e.toUserMessage()
                            } finally {
                                busy = false
                            }
                        }
                    },
                    modifier = Modifier.fillMaxWidth().height(50.dp)
                ) {
                    if (busy) CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onPrimary)
                    else Text(if (isCreate) "Initialize Vault" else "Unlock Vault")
                }
                Spacer(Modifier.height(8.dp))
                TextButton(onClick = { repository.logout() }) { Text("Sign Out") }
            }
        }
    }
}
