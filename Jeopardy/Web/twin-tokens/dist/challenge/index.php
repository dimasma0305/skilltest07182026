<?php
final class TransferTicket {
    public string $source = '';
    public string $destination = '';
    public function __destruct() {
        if (str_starts_with($this->source, '/tmp/uploads/') && $this->destination === '/tmp/queue/current.bin') {
            @mkdir('/tmp/queue', 0700, true);
            @rename($this->source, $this->destination);
        }
    }
}

$path = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);
header('X-Bridge: PHP-serialize -> Java-ObjectInputStream');
if ($path === '/') {
    header('Content-Type: text/html');
    echo '<!doctype html><title>Twin Tokens</title><style>body{font:16px system-ui;max-width:760px;margin:4rem auto;background:#17191c;color:#eee}code{background:#292d32;padding:.3rem}</style><h1>Archive bridge</h1><p>Upload a binary job with <code>POST /upload</code>. The response gives its temporary source path.</p><p>Submit a base64 transfer ticket to <code>POST /transfer</code>, then call <code>POST /process</code>. The Java job contract is public at <code>/client/ArchiveJob.java</code>.</p>';
    return;
}
if ($path === '/client/ArchiveJob.java') { header('Content-Type: text/plain'); readfile(__DIR__ . '/ArchiveJob.java'); return; }
if ($path === '/upload' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    $id = bin2hex(random_bytes(6)); @mkdir('/tmp/uploads', 0700, true); $target = "/tmp/uploads/$id.bin";
    file_put_contents($target, file_get_contents('php://input'));
    header('Content-Type: application/json'); echo json_encode(['source' => $target]); return;
}
if ($path === '/transfer' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    $body = json_decode(file_get_contents('php://input'), true) ?: [];
    $decoded = base64_decode($body['ticket'] ?? '', true);
    if ($decoded === false) { http_response_code(400); echo 'bad ticket'; return; }
    @unserialize($decoded, ['allowed_classes' => ['TransferTicket']]);
    header('Content-Type: application/json'); echo json_encode(['status' => 'queued']); return;
}
if ($path === '/process' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    if (!file_exists('/tmp/queue/current.bin')) { http_response_code(409); echo 'queue empty'; return; }
    exec('java -cp /app Worker 2>&1', $output, $status);
    header('Content-Type: application/json'); echo json_encode(['status' => $status, 'worker' => $output]); return;
}
if ($path === '/result') {
    if (!file_exists('/tmp/result')) { http_response_code(404); echo 'no result'; return; }
    header('Content-Type: text/plain'); readfile('/tmp/result'); return;
}
http_response_code(404); echo 'not found';
