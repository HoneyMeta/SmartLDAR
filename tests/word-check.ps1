# Checks report templates against real office software (docs/design-templates.md 8).
# 1. LibreOffice saves a template from HTML (placeholders split across runs by formatting,
#    a table loop); with -Word, Word also makes one (adds a text box, a header and a PAGE field).
# 2. The Go test TestWriteSamples fills them and the synthetic samples.
# 3. Every filled document is converted by LibreOffice; with -Word also opened in Word and saved as PDF.
# -WordRead only opens the filled documents in Word and reads them: no template made by Word, no PDF.
#    For a Word that is not activated, which cannot edit or save (making a template then hangs).
# -More <folder>: other documents (e.g. reports exported from a running server) to open in Word as well.
# Word automation needs an interactive session (it hangs over SSH).
# Run from the repository root on a Windows machine with Go and LibreOffice.
param([string]$Dir = (Join-Path $env:TEMP 'smartldar-docxtpl'), [switch]$Word, [switch]$WordRead, [string]$More = '')
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force $Dir | Out-Null
Get-ChildItem $Dir -File | Remove-Item -Force
$soffice = 'C:\Program Files\LibreOffice\program\soffice.exe'
$loProfile = 'file:///' + ($Dir -replace '\\', '/') + '/lo_profile'

$html = @'
<html><body>
<p>Report: {{<b>enterprise</b>.name}}</p>
<p>Period: {{period.from}} to {{period.<i>to}}</i></p>
<table border="1"><tr><td>No</td><td>Code</td><td>Value</td></tr>
<tr><td>{{#leaks}}{{n}}</td><td>{{<b>code</b>}}</td><td>{{sv}} ppm{{/leaks}}</td></tr></table>
<p align="right">{{%seal}}</p>
<p>Remark: {{remark}}</p>
</body></html>
'@
Set-Content -Path (Join-Path $Dir 'lo.html') -Value $html -Encoding ASCII
& $soffice "-env:UserInstallation=$loProfile" --headless --norestore --infilter='HTML (StarWriter)' --convert-to 'docx:MS Word 2007 XML' --outdir $Dir (Join-Path $Dir 'lo.html') | Out-Null
Move-Item (Join-Path $Dir 'lo.docx') (Join-Path $Dir 'tpl_lo.docx')

if ($Word) {
$app = New-Object -ComObject Word.Application
$app.Visible = $false
$app.DisplayAlerts = 0
try {
    $d = $app.Documents.Add()
    $sel = $app.Selection
    $sel.TypeText('Report: {{')
    $sel.Font.Bold = 1; $sel.TypeText('enterprise'); $sel.Font.Bold = 0
    $sel.TypeText('.name}}')
    $sel.TypeParagraph()
    $sel.TypeText('Period: {{period.from}} to {{period.')
    $sel.Font.Italic = 1; $sel.TypeText('to}}'); $sel.Font.Italic = 0
    $sel.TypeParagraph()
    $t = $d.Tables.Add($sel.Range, 2, 3)
    $t.Borders.Enable = 1
    $t.Cell(1, 1).Range.Text = 'No'
    $t.Cell(1, 2).Range.Text = 'Code'
    $t.Cell(1, 3).Range.Text = 'Value'
    $t.Cell(2, 1).Range.Text = '{{#leaks}}{{n}}'
    $t.Cell(2, 2).Range.Text = '{{code}}'
    $t.Cell(2, 3).Range.Text = '{{sv}} ppm{{/leaks}}'
    $sel.EndKey(6) | Out-Null
    $sel.TypeParagraph()
    $sel.ParagraphFormat.Alignment = 2
    $sel.TypeText('{{%seal}}')
    $sel.TypeParagraph()
    $sel.ParagraphFormat.Alignment = 0
    $sel.TypeText('Remark: {{remark}}')
    $box = $d.Shapes.AddTextbox(1, 300, 60, 200, 40)
    $box.TextFrame.TextRange.Text = 'Org: {{org.name}}'
    $d.Sections.Item(1).Headers.Item(1).Range.Text = 'Header {{org.name}}'
    $fr = $d.Sections.Item(1).Footers.Item(1).Range
    $fr.Text = 'Page '
    $fr.Collapse(0)
    $fr.Fields.Add($fr, 33) | Out-Null
    $d.SaveAs2((Join-Path $Dir 'tpl_word.docx'), 12)
    $d.Close(0)
} finally {
    $app.Quit()
    [void][Runtime.InteropServices.Marshal]::ReleaseComObject($app)
}
}

Push-Location server
$env:DOCXTPL_SAMPLES = $Dir
go test ./internal/docxtpl -run TestWriteSamples -count=1 -v 2>&1 | Select-Object -Last 3
Remove-Item Env:DOCXTPL_SAMPLES
Pop-Location

if ($Word -or $WordRead) {
$app = New-Object -ComObject Word.Application
$app.Visible = $false
$app.DisplayAlerts = 0
try {
    $docs = @(Get-ChildItem $Dir -Filter *.docx | Where-Object { $_.Name -notlike 'tpl_*' })
    if ($More) { $docs += @(Get-ChildItem $More -Filter *.docx) }
    foreach ($f in $docs) {
        try {
            $doc = $app.Documents.Open($f.FullName, $false, $true, $false)
            $text = $doc.Content.Text -replace "`r", ' | ' -replace '\s+', ' '
            $pages = $doc.ComputeStatistics(2); $tables = $doc.Tables.Count; $pics = $doc.InlineShapes.Count + $doc.Shapes.Count
            if ($Word) { $doc.SaveAs2([IO.Path]::ChangeExtension($f.FullName, '.word.pdf'), 17) }
            $doc.Close(0)
            'WORD OK   ' + $f.Name + ' (' + $pages + ' pages, ' + $tables + ' tables, ' + $pics + ' pictures) : ' + $text.Substring(0, [Math]::Min(260, $text.Length))
        } catch {
            'WORD FAIL ' + $f.Name + ' : ' + $_.Exception.Message
        }
    }
} finally {
    $app.Quit()
    [void][Runtime.InteropServices.Marshal]::ReleaseComObject($app)
}
}

foreach ($f in Get-ChildItem $Dir -Filter *.docx | Where-Object { $_.Name -notlike 'tpl_*' }) {
    & $soffice "-env:UserInstallation=$loProfile" --headless --norestore --convert-to pdf --outdir $Dir $f.FullName | Out-Null
    & $soffice "-env:UserInstallation=$loProfile" --headless --norestore --convert-to 'txt:Text (encoded):UTF8' --outdir $Dir $f.FullName | Out-Null
    $txt = [IO.Path]::ChangeExtension($f.FullName, '.txt')
    if (Test-Path $txt) {
        $c = (Get-Content $txt -Raw -Encoding UTF8) -replace '\s+', ' '
        'LO OK     ' + $f.Name + ' : ' + $c.Substring(0, [Math]::Min(260, $c.Length))
    } else {
        'LO FAIL   ' + $f.Name
    }
}
