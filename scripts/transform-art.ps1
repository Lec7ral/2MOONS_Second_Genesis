# Transforma el arte original de 2Moons al look "Second Genesis".
# Conserva las siluetas y detalles de cada original; aplica gradación de color,
# encuadre orbital coherente y compresión optimizada.
# Uso: powershell -ExecutionPolicy Bypass -File scripts\transform-art.ps1
Add-Type -AssemblyName System.Drawing

$root = (Get-Location).Path
$orig = Join-Path $root 'frontend\static\original\styles\theme\gow'
$out = Join-Path $root 'frontend\static\images'
foreach ($d in 'elements','planets','planets-small','resources','backgrounds','menu','alliance') {
	New-Item -ItemType Directory -Force -Path (Join-Path $out $d) | Out-Null
}

function ToArgb([System.Drawing.Image]$img) {
	$b = New-Object System.Drawing.Bitmap($img.Width, $img.Height, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g = [System.Drawing.Graphics]::FromImage($b)
	$g.InterpolationMode = 'HighQualityBicubic'
	$g.Clear([System.Drawing.Color]::Transparent)
	$g.DrawImageUnscaled($img, 0, 0)
	$g.Dispose()
	return $b
}

# Gradación en bloque (LockBits) contraste + sombras azul profundo + tinte de acento.
function Grade([System.Drawing.Bitmap]$bmp, [double[]]$accent, [double]$warmKeep = 0.35) {
	$rect = New-Object System.Drawing.Rectangle(0, 0, $bmp.Width, $bmp.Height)
	$data = $bmp.LockBits($rect, [System.Drawing.Imaging.ImageLockMode]::ReadWrite, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$len = [math]::Abs($data.Stride) * $bmp.Height
	$bytes = New-Object byte[] $len
	[System.Runtime.InteropServices.Marshal]::Copy($data.Scan0, $bytes, 0, $len)
	for ($i = 0; $i -lt $len; $i += 4) {
		$a = $bytes[$i + 3]
		if ($a -eq 0) { continue }
		$r = $bytes[$i + 2]; $g = $bytes[$i + 1]; $b = $bytes[$i]
		$lum = (0.299 * $r + 0.587 * $g + 0.114 * $b) / 255.0
		$dark = 1.0 - $lum
		# Contraste suave y sombras hacia azul orbital.
		$r = (($r - 128) * 1.07 + 128) * (0.72 + 0.28 * $warmKeep) + 6 * $dark
		$g = (($g - 128) * 1.07 + 128) * (0.80 + 0.20 * $warmKeep) + 11 * $dark
		$b = (($b - 128) * 1.07 + 128) * 0.90 + 24 * $dark
		# Tinte de acento en medios y luces sin lavar el original.
		$mix = 0.08 + 0.14 * $lum
		$r = $r * (1 - $mix) + $accent[0] * $mix
		$g = $g * (1 - $mix) + $accent[1] * $mix
		$b = $b * (1 - $mix) + $accent[2] * $mix
		$bytes[$i + 2] = [byte][math]::Min(255, [math]::Max(0, $r))
		$bytes[$i + 1] = [byte][math]::Min(255, [math]::Max(0, $g))
		$bytes[$i]     = [byte][math]::Min(255, [math]::Max(0, $b))
	}
	[System.Runtime.InteropServices.Marshal]::Copy($bytes, 0, $data.Scan0, $len)
	$bmp.UnlockBits($data)
}

function SaveJpeg([System.Drawing.Bitmap]$bmp, [string]$path, [int]$quality = 88) {
	$codec = [System.Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object { $_.MimeType -eq 'image/jpeg' } | Select-Object -First 1
	$par = New-Object System.Drawing.Imaging.EncoderParameters(1)
	$par.Param[0] = New-Object System.Drawing.Imaging.EncoderParameter([System.Drawing.Imaging.Encoder]::Quality, [long]$quality)
	$bmp.Save($path, $codec, $par)
	$par.Dispose()
}

function AccentFor([int]$id) {
	if ($id -ge 601 -and $id -le 615) { return @(251, 113, 133) } # oficiales: rosa
	if ($id -ge 401 -and $id -le 411) { return @(52, 211, 153) }  # defensas: esmeralda
	if ($id -ge 202 -and $id -le 220 -or $id -ge 502 -and $id -le 503) { return @(245, 185, 66) } # naves: ámbar
	if ($id -ge 106 -and $id -le 199) { return @(167, 139, 250) } # investigación: violeta
	return @(56, 189, 248)                                        # edificios: cian
}

# 1) Elementos: 128x128 enmarcados sobre fondo orbital, fieles al original.
$elementFiles = Get-ChildItem (Join-Path $orig 'gebaeude') -File | Where-Object { $_.Extension -in '.gif','.jpg','.png' }
$count = 0
foreach ($f in $elementFiles) {
	$id = 0
	if (-not [int]::TryParse([System.IO.Path]::GetFileNameWithoutExtension($f.Name), [ref]$id)) { continue }
	$src = [System.Drawing.Image]::FromFile($f.FullName)
	$bmp = ToArgb $src
	$src.Dispose()
	Grade $bmp (AccentFor $id) $(if ($id -ge 601) { 0.55 } else { 0.45 })
	$accent = AccentFor $id
	$canvas = New-Object System.Drawing.Bitmap(128, 128, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g = [System.Drawing.Graphics]::FromImage($canvas)
	$g.InterpolationMode = 'HighQualityBicubic'
	$g.SmoothingMode = 'AntiAlias'
	$bg = New-Object System.Drawing.Drawing2D.LinearGradientBrush((New-Object System.Drawing.Point(0,0)), (New-Object System.Drawing.Point(128,128)), [System.Drawing.Color]::FromArgb(255,5,11,22), [System.Drawing.Color]::FromArgb(255,11,26,44))
	$g.FillRectangle($bg, 0, 0, 128, 128)
	$penGrid = New-Object System.Drawing.Pen([System.Drawing.Color]::FromArgb(14, 125, 211, 252), 1)
	for ($p = 16; $p -lt 128; $p += 16) {
		$g.DrawLine($penGrid, $p, 0, $p, 128)
		$g.DrawLine($penGrid, 0, $p, 128, $p)
	}
	# Arte original escalado conservando proporción (120x145 -> 104x126 max).
	$scale = [math]::Min(104.0 / $bmp.Width, 108.0 / $bmp.Height)
	$w = [int]($bmp.Width * $scale); $h = [int]($bmp.Height * $scale)
	$x = [int]((128 - $w) / 2); $y = [int]((128 - $h) / 2)
	$g.DrawImage($bmp, $x, $y, $w, $h)
	# Marco fino + esquinas orbitales en el color de categoría.
	$col = [System.Drawing.Color]::FromArgb(110, [int]$accent[0], [int]$accent[1], [int]$accent[2])
	$pen = New-Object System.Drawing.Pen($col, 1.5)
	$g.DrawRectangle($pen, 2, 2, 123, 123)
	$strong = New-Object System.Drawing.Pen([System.Drawing.Color]::FromArgb(210, [int]$accent[0], [int]$accent[1], [int]$accent[2]), 2)
	foreach ($corner in @(@(2,2,10,2),@(2,2,2,10),@(126,2,118,2),@(126,2,126,10),@(2,126,10,126),@(2,126,2,118),@(126,126,118,126),@(126,126,126,118))) {
		$g.DrawLine($strong, $corner[0], $corner[1], $corner[2], $corner[3])
	}
	$g.Dispose(); $bmp.Dispose(); $bg.Dispose(); $pen.Dispose(); $strong.Dispose(); $penGrid.Dispose()
	SaveJpeg $canvas (Join-Path $out "elements\$id.jpg") 86
	$canvas.Dispose()
	$count++
}
"elementos transformados: $count"

# 2) Planetas: gradación fría con halo cian/violeta, 256px y 64px.
$planetAccent = @(56, 189, 248)
$planetCount = 0
foreach ($f in (Get-ChildItem (Join-Path $orig 'planeten') -File | Where-Object { $_.Extension -eq '.jpg' })) {
	$src = [System.Drawing.Image]::FromFile($f.FullName)
	$bmp = ToArgb $src
	$src.Dispose()
	Grade $bmp $planetAccent 0.55
	$big = New-Object System.Drawing.Bitmap(256, 256, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g = [System.Drawing.Graphics]::FromImage($big)
	$g.InterpolationMode = 'HighQualityBicubic'
	$g.Clear([System.Drawing.Color]::FromArgb(255, 4, 9, 20))
	$g.DrawImage($bmp, 0, 0, 256, 256)
	$g.Dispose()
	SaveJpeg $big (Join-Path $out "planets\$($f.BaseName).jpg") 84
	$small = New-Object System.Drawing.Bitmap(64, 64, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g2 = [System.Drawing.Graphics]::FromImage($small)
	$g2.InterpolationMode = 'HighQualityBicubic'
	$g2.DrawImage($big, 0, 0, 64, 64)
	$g2.Dispose()
	SaveJpeg $small (Join-Path $out "planets-small\s_$($f.BaseName).jpg") 82
	$small.Dispose(); $big.Dispose(); $bmp.Dispose()
	$planetCount++
}
"planetas transformados: $planetCount"

# 3) Iconos de recursos: teñidos al color semántico, 32x32 PNG transparente.
$resColors = @{
	metal = @(245, 185, 66); crystal = @(56, 189, 248); deuterium = @(167, 139, 250);
	energy = @(52, 211, 153); darkmatter = @(251, 113, 133)
}
foreach ($key in $resColors.Keys) {
	$src = [System.Drawing.Image]::FromFile((Join-Path $orig "images\$key.gif"))
	$bmp = ToArgb $src
	$src.Dispose()
	$accent = $resColors[$key]
	$rect = New-Object System.Drawing.Rectangle(0, 0, $bmp.Width, $bmp.Height)
	$data = $bmp.LockBits($rect, [System.Drawing.Imaging.ImageLockMode]::ReadWrite, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$bytes = New-Object byte[] ([math]::Abs($data.Stride) * $bmp.Height)
	[System.Runtime.InteropServices.Marshal]::Copy($data.Scan0, $bytes, 0, $bytes.Length)
	for ($i = 0; $i -lt $bytes.Length; $i += 4) {
		$a = $bytes[$i + 3]
		if ($a -eq 0) { continue }
		$lum = (0.299 * $bytes[$i+2] + 0.587 * $bytes[$i+1] + 0.114 * $bytes[$i]) / 255.0
		$bytes[$i+2] = [byte][math]::Min(255, [int]($accent[0] * (0.45 + 0.75 * $lum)))
		$bytes[$i+1] = [byte][math]::Min(255, [int]($accent[1] * (0.45 + 0.75 * $lum)))
		$bytes[$i]   = [byte][math]::Min(255, [int]($accent[2] * (0.45 + 0.75 * $lum)))
	}
	[System.Runtime.InteropServices.Marshal]::Copy($bytes, 0, $data.Scan0, $bytes.Length)
	$bmp.UnlockBits($data)
	$canvas = New-Object System.Drawing.Bitmap(32, 32, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g = [System.Drawing.Graphics]::FromImage($canvas)
	$g.InterpolationMode = 'HighQualityBicubic'
	$g.Clear([System.Drawing.Color]::Transparent)
	$g.DrawImage($bmp, 2, 5, 28, 22)
	$g.Dispose()
	$canvas.Save((Join-Path $out "resources\$key.png"), [System.Drawing.Imaging.ImageFormat]::Png)
	$canvas.Dispose(); $bmp.Dispose()
}
"iconos de recursos transformados: 5"

# 4) Fondos y arte de menú: gradación orbital, compresión ajustada.
foreach ($pair in @(@('img\bkd_page.jpg','backgrounds\page.jpg',1920,1080,80), @('..\..\resource\images\banner.jpg','backgrounds\banner.jpg',1400,320,85))) {
	$srcPath = Join-Path $orig $pair[0]
	if (-not (Test-Path $srcPath)) { continue }
	$src = [System.Drawing.Image]::FromFile($srcPath)
	$bmp = ToArgb $src
	$src.Dispose()
	Grade $bmp @(56, 189, 248) 0.35
	$dest = New-Object System.Drawing.Bitmap([int]$pair[2], [int]$pair[3], [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
	$g = [System.Drawing.Graphics]::FromImage($dest)
	$g.InterpolationMode = 'HighQualityBicubic'
	$g.DrawImage($bmp, 0, 0, $dest.Width, $dest.Height)
	$g.Dispose()
	SaveJpeg $dest (Join-Path $out $pair[1]) ([int]$pair[4])
	$dest.Dispose(); $bmp.Dispose()
}
foreach ($f in (Get-ChildItem (Join-Path $orig 'img') -File | Where-Object { $_.Name -like 'menu*' -and $_.Extension -eq '.png' })) {
	$src = [System.Drawing.Image]::FromFile($f.FullName)
	$bmp = ToArgb $src
	$src.Dispose()
	Grade $bmp @(56, 189, 248) 0.30
	$bmp.Save((Join-Path $out "menu\$($f.Name)"), [System.Drawing.Imaging.ImageFormat]::Png)
	$bmp.Dispose()
}
"fondos y menú transformados"

# 5) Emblemas de permisos de alianza.
$allyDir = Join-Path $root 'frontend\static\original\styles\resource\images\alliance'
if (Test-Path $allyDir) {
	foreach ($f in (Get-ChildItem $allyDir -File | Where-Object { $_.Extension -eq '.png' })) {
		$src = [System.Drawing.Image]::FromFile($f.FullName)
		$bmp = ToArgb $src
		$src.Dispose()
		Grade $bmp @(56, 189, 248) 0.35
		$bmp.Save((Join-Path $out "alliance\$($f.Name)"), [System.Drawing.Imaging.ImageFormat]::Png)
		$bmp.Dispose()
	}
	"emblemas de alianza transformados"
}

$total = (Get-ChildItem -Recurse -File $out | Measure-Object Length -Sum)
"total arte Second Genesis: $($total.Count) ficheros, $([math]::Round($total.Sum / 1MB, 2)) MB"
