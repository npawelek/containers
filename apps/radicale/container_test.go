package main

import (
	"testing"

	helpers "github.com/npawelek/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/npawelek/radicale:rolling")

	helpers.RequireCommandSucceeds(t, image, nil, "python3", "-c", `
import base64, bcrypt, http.client, os, subprocess, time

with open("/tmp/users", "w") as f:
    f.write("test:" + bcrypt.hashpw(b"secret", bcrypt.gensalt()).decode() + "\n")

log = open("/tmp/radicale.log", "w")
server = subprocess.Popen(["python3", "/entrypoint.py", "--server-hosts", "127.0.0.1:5233",
                           "--auth-htpasswd-filename", "/tmp/users"], stderr=log,
                          env={**os.environ, "HOST_IP": "127.0.0.1"})

def request(method, path, body=None, password="secret", headers=None):
    for _ in range(50):
        try:
            conn = http.client.HTTPConnection("127.0.0.1", 5233)
            auth = base64.b64encode(b"test:" + password.encode()).decode()
            conn.request(method, path, body, {"Authorization": "Basic " + auth, **(headers or {})})
            resp = conn.getresponse()
            return resp.status, resp.read().decode()
        except ConnectionRefusedError:
            time.sleep(0.2)
    raise SystemExit("radicale did not start")

status, _ = request("GET", "/.web/")
assert status == 200, status

status, _ = request("PROPFIND", "/test/", password="wrong", headers={"Depth": "0"})
assert status == 401, status

status, _ = request("MKCOL", "/test/contacts/",
    '<?xml version="1.0"?><mkcol xmlns="DAV:" xmlns:CR="urn:ietf:params:xml:ns:carddav">'
    '<set><prop><resourcetype><collection/><CR:addressbook/></resourcetype></prop></set></mkcol>')
assert status == 201, status

vcard = "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a\r\nFN:Test Contact\r\nN:Contact;Test;;;\r\nEND:VCARD\r\n"
status, _ = request("PUT", "/test/contacts/a.vcf", vcard, headers={"Content-Type": "text/vcard"})
assert status == 201, status

status, body = request("GET", "/test/contacts/a.vcf")
assert status == 200 and "FN:Test Contact" in body, (status, body)

probe = {"User-Agent": "kube-probe/1.36"}
status, _ = request("GET", "/.web/", headers=probe)
assert status == 200, status
status, _ = request("GET", "/test/contacts/missing.vcf", headers=probe)
assert status == 404, status
status, _ = request("GET", "/test/contacts/a.vcf", headers={**probe, "X-Forwarded-For": "203.0.113.7"})
assert status == 200, status

server.terminate()
server.wait()
with open("/tmp/radicale.log") as f:
    output = f.read()
print(output)
probe_lines = [line for line in output.splitlines() if "kube-probe" in line]
assert len(probe_lines) == 1 and "forwarded for '203.0.113.7'" in probe_lines[0], probe_lines
assert "GET response status for '/.web/'" in output
assert output.count("GET response status for '/.web/'") == 1
assert "GET response status for '/test/contacts/missing.vcf'" in output
assert "GET request for '/test/contacts/a.vcf'" in output
`)
}
