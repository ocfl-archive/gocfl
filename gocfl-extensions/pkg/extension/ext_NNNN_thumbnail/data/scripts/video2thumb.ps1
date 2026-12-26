Param (
    [Parameter(Mandatory=$true, ValueFromPipeline=$false)]
    [string]$Source,

    [Parameter(Mandatory=$true, ValueFromPipeline=$false)]
    [string]$Destination,

    [Parameter(Mandatory=$false, ValueFromPipeline=$false)]
    [string]$Background = "none",

    [Parameter(Mandatory=$false, ValueFromPipeline=$false)]
    [int]$Width = 256,

    [Parameter(Mandatory=$false, ValueFromPipeline=$false)]
    [int]$Height = 256
)

$ffmpegparams = "%%FFMPEG_PARAMS%% -ss 00:00:35 -i $($Source) -frames:v 1 $($Destination).png".Trim()
Start-Process -FilePath "%%FFMPEG_BIN%%" -ArgumentList $ffmpegparams -NoNewWindow -Wait

$convertParams = "%%CONVERT_SUB%% %%CONVERT_PARAMS%% $($Destination).png -resize $($Width)x$($Height) -background $($Background) -gravity Center -extent $($Width)x$($Height) $($Destination)".Trim()
Start-Process -FilePath "%%CONVERT_BIN%%" -ArgumentList $convertParams -NoNewWindow -Wait

Remove-Item -Path "$($Destination).png"
