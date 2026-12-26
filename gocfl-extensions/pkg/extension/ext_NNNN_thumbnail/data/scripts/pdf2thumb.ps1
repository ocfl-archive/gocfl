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

$gsparams = "%%GHOSTSCRIPT_PARAMS%% -dNOPAUSE -dBATCH -sDEVICE=png16m -dFirstPage=1 -dLastPage=1 -sOutputFile=$($Destination).png $($Source)".Trim()
Start-Process -FilePath "%%GHOSTSCRIPT_BIN%%" -ArgumentList $gsparams -NoNewWindow -Wait

$convertParams = "%%CONVERT_SUB%% %%CONVERT_PARAMS%% $($Destination).png -resize $($Width)x$($Height) -background $($Background) -gravity Center -extent $($Width)x$($Height) $($Destination)".Trim()
Start-Process -FilePath "%%CONVERT_BIN%%" -ArgumentList $convertParams -NoNewWindow -Wait

Remove-Item -Path "$($Destination).png"
