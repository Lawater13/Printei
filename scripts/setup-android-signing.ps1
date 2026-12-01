$ErrorActionPreference = 'Stop'
$repo = 'Lawater13/Printei'
function Invoke-Checked {
    param([string]$Program,[string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "Falha em $Program (codigo $LASTEXITCODE)." }
}
function Get-RandomPassword {
    $bytes = New-Object byte[] 32
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($bytes); return ([Convert]::ToBase64String($bytes)).Replace('/','_').Replace('+','-') } finally { $rng.Dispose() }
}
$gh = Get-Command gh -ErrorAction SilentlyContinue
if (-not $gh) { throw 'Instale GitHub CLI: winget install --id GitHub.cli -e. Abra novo PowerShell e execute novamente.' }
$keytool = Get-Command keytool -ErrorAction SilentlyContinue
if (-not $keytool) {
    if ($env:JAVA_HOME -and (Test-Path (Join-Path $env:JAVA_HOME 'bin\keytool.exe'))) { $keytool = Join-Path $env:JAVA_HOME 'bin\keytool.exe' }
    else { throw 'Instale um JDK: winget install --id EclipseAdoptium.Temurin.17.JDK -e. Abra novo PowerShell.' }
} else { $keytool = $keytool.Source }
& gh auth status --hostname github.com 2>$null
if ($LASTEXITCODE -ne 0) { Invoke-Checked 'gh' @('auth','login','--hostname','github.com','--web') }
$names = @('PRINTEI_ANDROID_KEYSTORE','PRINTEI_ANDROID_STORE_PASSWORD','PRINTEI_ANDROID_KEY_PASSWORD')
$existing = & gh secret list --repo $repo --json name
if ($LASTEXITCODE -ne 0) { throw 'Sem permissao para administrar os segredos do repositorio.' }
$existingNames = @(($existing | ConvertFrom-Json) | ForEach-Object { $_.name })
$count = @($names | Where-Object { $existingNames -contains $_ }).Count
$folder = Join-Path $env:LOCALAPPDATA 'PrinteiAndroidSigning'
$store = Join-Path $folder 'printei.jks'
$passwordFile = Join-Path $folder 'password.dpapi'
if ($count -eq 3) {
    Write-Host 'Segredos existentes preservados. Nenhuma chave sera substituida.'
} else {
    if ($count -gt 0 -and (-not (Test-Path $store) -or -not (Test-Path $passwordFile))) {
        throw 'Configuracao parcial e chave local ausente. Nao sera criada outra chave para evitar invalidar atualizacoes.'
    }
    New-Item -ItemType Directory -Path $folder -Force | Out-Null
    if ((Test-Path $store) -xor (Test-Path $passwordFile)) { throw 'Backup de assinatura incompleto. Nao sobrescreva.' }
    if (-not (Test-Path $store)) {
        $password = Get-RandomPassword
        $env:PRINTEI_LOCAL_PASS = $password
        try {
            Invoke-Checked $keytool @('-genkeypair','-keystore',$store,'-storetype','JKS','-storepass:env','PRINTEI_LOCAL_PASS','-keypass:env','PRINTEI_LOCAL_PASS','-alias','printei','-keyalg','RSA','-keysize','3072','-validity','10000','-dname','CN=Printei Hub Android,O=Printei,C=BR')
            ConvertTo-SecureString $password -AsPlainText -Force | ConvertFrom-SecureString | Set-Content -LiteralPath $passwordFile
        } finally { Remove-Item Env:PRINTEI_LOCAL_PASS -ErrorAction SilentlyContinue }
    } else {
        $secure = Get-Content -LiteralPath $passwordFile | ConvertTo-SecureString
        $password = (New-Object System.Management.Automation.PSCredential('printei',$secure)).GetNetworkCredential().Password
    }
    $values = @{
        PRINTEI_ANDROID_KEYSTORE = [Convert]::ToBase64String([IO.File]::ReadAllBytes($store))
        PRINTEI_ANDROID_STORE_PASSWORD = $password
        PRINTEI_ANDROID_KEY_PASSWORD = $password
    }
    foreach ($name in $names) {
        if ($existingNames -contains $name) { continue }
        $values[$name] | & gh secret set $name --repo $repo
        if ($LASTEXITCODE -ne 0) { throw "Falha ao salvar $name. Execute novamente neste mesmo computador." }
    }
    Write-Host "Chave gerada e protegida. Backup local: $folder"
    Write-Host 'Guarde o arquivo JKS e uma copia segura da senha. A senha DPAPI so e recuperavel neste usuario Windows.'
}
$release = & gh release view android-v1.0.2 --repo $repo --json tagName 2>$null
if ($LASTEXITCODE -eq 0) { Write-Host 'V1.0.2 ja publicada. Nenhuma nova compilacao necessaria.' }
else { Invoke-Checked 'gh' @('workflow','run','android.yml','--repo',$repo,'--ref','main'); Write-Host 'Compilacao solicitada.' }
Write-Host 'Acompanhe: https://github.com/Lawater13/Printei/actions'
