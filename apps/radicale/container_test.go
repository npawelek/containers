package main

import (
	"testing"

	helpers "github.com/npawelek/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/npawelek/radicale:rolling")

	helpers.RequireCommandSucceeds(t, image, nil, "python3", "-c", `
import base64, bcrypt, http.client, subprocess, time

with open("/tmp/users", "w") as f:
    f.write("test:" + bcrypt.hashpw(b"secret", bcrypt.gensalt()).decode() + "\n")

subprocess.Popen(["radicale", "--server-hosts", "127.0.0.1:5233",
                  "--auth-htpasswd-filename", "/tmp/users"])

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
`)
}
