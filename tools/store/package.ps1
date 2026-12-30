# Builds the Store package. The Store signs it, so it is made without a signature.
$ErrorActionPreference = 'Stop'
if ($env:PKG_VERSION -notmatch '^\d+\.\d+(\.\d+)?$') { throw 'a version looks like 1.5 or 1.5.1' }
$v = [version]$env:PKG_VERSION
$full = '{0}.{1}.{2}.0' -f $v.Major, $v.Minor, [Math]::Max(0, $v.Build)
$dir = 'out/package'
New-Item -ItemType Directory -Force "$dir/Assets" | Out-Null
$env:CGO_ENABLED = '0'
go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$env:PKG_VERSION" -o "$PWD/$dir/TokenCat.exe" .
if ($LASTEXITCODE) { throw 'build failed' }
Copy-Item tools/store/Assets/* "$dir/Assets"
$x = Get-Content tools/store/AppxManifest.xml -Raw -Encoding utf8
$safe = { param($s) [Security.SecurityElement]::Escape($s) }
$x = $x.Replace('@NAME@', (& $safe $env:PKG_NAME)).Replace('@PUBLISHER@', (& $safe $env:PKG_PUBLISHER)).Replace('@SHOWN@', (& $safe $env:PKG_SHOWN)).Replace('@VERSION@', $full)
[IO.File]::WriteAllText((Join-Path (Get-Location) "$dir/AppxManifest.xml"), $x, [Text.UTF8Encoding]::new($false))
$tool = Get-ChildItem 'C:\Program Files (x86)\Windows Kits\10\bin\*\x64\makeappx.exe' | Sort-Object FullName | Select-Object -Last 1
if (-not $tool) { throw 'the Windows SDK is not here' }
& $tool.FullName pack /o /d $dir /p out/TokenCat.msix
if ($LASTEXITCODE) { throw 'makeappx failed' }
