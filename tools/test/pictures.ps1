# Puts small pictures of the desktop into the log itself, for whoever can only read that.
Add-Type -AssemblyName System.Drawing
$jpeg = [Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object MimeType -eq 'image/jpeg'
$how = New-Object Drawing.Imaging.EncoderParameters 1
$how.Param[0] = New-Object Drawing.Imaging.EncoderParameter ([Drawing.Imaging.Encoder]::Quality), 72L
foreach ($f in Get-ChildItem out/*.png) {
  $i = [Drawing.Image]::FromFile($f.FullName)
  $m = New-Object IO.MemoryStream
  $i.Save($m, $jpeg, $how); $i.Dispose()
  $t = [Convert]::ToBase64String($m.ToArray())
  for ($n = 0; $n -lt $t.Length; $n += 4000) { Write-Host "PIC $($f.BaseName) $($t.Substring($n, [Math]::Min(4000, $t.Length - $n)))" }
}
