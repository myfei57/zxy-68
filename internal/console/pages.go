package console

import "fmt"

const pageShell = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
body{font-family:system-ui,sans-serif;margin:2rem;color:#223}
h1{font-size:1.4rem}
.card{border:1px solid #ccc;border-radius:8px;padding:1rem;max-width:36rem;margin-top:1rem}
pre{white-space:pre-wrap}
</style>
</head>
<body>
<h1>%s</h1>
<div class="card" id="panel">正在加载…</div>
<script>
fetch(%q).then(function(r){return r.json()}).then(function(d){
document.getElementById("panel").innerHTML="<pre>"+JSON.stringify(d,null,2)+"</pre>";
}).catch(function(e){
document.getElementById("panel").textContent="加载失败："+e;
});
</script>
</body>
</html>`

func mirrorHTML() string {
	return buildPage("镜场控制台", "/api/mirror")
}

func receiverHTML() string {
	return buildPage("吸热器控制台", "/api/receiver")
}

func saltHTML() string {
	return buildPage("熔盐控制台", "/api/salt")
}

func alarmsHTML() string {
	return buildPage("告警控制台", "/api/alarms")
}

func buildPage(title, endpoint string) string {
	return fmt.Sprintf(pageShell, title, title, endpoint)
}
