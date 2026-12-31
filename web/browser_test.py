"""Tests what Go cannot see: the back button, saving, the waiting line and the photos that the phone keeps, in a real Chrome.

    CGO_ENABLED=0 go build -o /tmp/vinskap . && python3 web/browser_test.py /tmp/vinskap [part ...]

Needs Linux, Python 3.10 and Chrome, installed or as a flatpak. Each part has its own app with an empty database, a few invented bottles
and its own Chrome. Between them is a server that can be slow, or answer as a login or a broken server does.
"""
import base64, http.client, http.server, json, os, shutil, signal, socket, sqlite3, struct, subprocess, sys, tempfile, threading, time
import urllib.request, zlib
from concurrent.futures import ThreadPoolExecutor

NO_ANSWER = 'Fikk ikke svar.'
SLOW_WORDS = 'Treg forbindelse, venter fortsatt'
DRINK, BOTTLE, WISH = 'form[action="/annet/1"]', 'form[action="/bottle/1"]', 'form[action="/handleliste"]'
INTAKE = 'form[action="/photo/3/confirm"]'


class Tab:
    """One page in Chrome, through its DevTools port."""

    def __init__(self, url):
        host, path = url.removeprefix('ws://').split('/', 1)
        name, port = host.split(':')
        self.socket, self.n = socket.create_connection((name, int(port))), 0
        self.socket.settimeout(40)
        key = base64.b64encode(os.urandom(16)).decode()
        self.socket.sendall(f'GET /{path} HTTP/1.1\r\nHost: {host}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n'
                            f'Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n\r\n'.encode())
        head = b''
        while b'\r\n\r\n' not in head:
            head += self.read(1)

    def read(self, n):
        data = b''
        while len(data) < n:
            more = self.socket.recv(n - len(data))
            if not more:
                sys.exit('Chrome is gone')
            data += more
        return data

    def call(self, method, **params):
        self.n += 1
        data, mask = json.dumps({'id': self.n, 'method': method, 'params': params}).encode(), os.urandom(4)
        size = bytes([128 | len(data)]) if len(data) < 126 else b'\xfe' + struct.pack('>H', len(data))
        self.socket.sendall(b'\x81' + size + mask + bytes(c ^ mask[i % 4] for i, c in enumerate(data)))
        while True:
            n = self.read(2)[1] & 127
            if n > 125:
                n = int.from_bytes(self.read(2 if n == 126 else 8), 'big')
            answer = json.loads(self.read(n))
            if answer.get('id') == self.n:
                return answer.get('result', {})

    def js(self, code):
        """The value of an expression, or None between two pages."""
        return self.call('Runtime.evaluate', expression=code, returnByValue=True).get('result', {}).get('value')


def picture(width):
    """A PNG. Its width tells which one is on the page."""
    def chunk(kind, data):
        return struct.pack('>I', len(data)) + kind + data + struct.pack('>I', zlib.crc32(kind + data))
    return (b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', width, 1, 8, 0, 0, 0, 0)) +
            chunk(b'IDAT', zlib.compress(b'\0' * (width + 1))) + chunk(b'IEND', b''))


class Bench:
    """The app, the connection and Chrome for one part."""

    def __init__(self, binary, folder):
        self.binary, self.folder, self.db = binary, folder, folder + '/test.db'
        self.failed, self.chrome = 0, None
        self.delay, self.answer, self.refresh, self.age = 0, None, False, None  # what the connection does
        self.posts, self.compressed, self.asked = 0, 0, []  # what it saw
        with socket.socket() as s:
            s.bind(('127.0.0.1', 0))
            self.port = s.getsockname()[1]
        self.app = None
        try:
            self.start()
            self.stop()  # that made the tables
            self.fill_cabinet()
            self.start()
            self.connect()
            self.open_chrome()
        except BaseException:
            self.close()
            raise

    def start(self):
        with open(self.folder + '/app.log', 'a') as log:
            self.app = subprocess.Popen([self.binary, '-db', self.db, '-addr', f'127.0.0.1:{self.port}', '-model', 'http://127.0.0.1:9'],
                                        stdout=log, stderr=log)
        for _ in range(100):
            try:
                urllib.request.urlopen(f'http://127.0.0.1:{self.port}/', timeout=2)
                return
            except OSError:
                time.sleep(.1)
        sys.exit('the app does not answer:\n' + open(self.folder + '/app.log').read())

    def stop(self):
        self.app.terminate()
        self.app.wait()

    def close(self):
        if self.chrome:  # first, or it asks an app that is gone
            subprocess.run(['pkill', '-9', '-f', f'user-data-dir={self.folder}/chrome'])
            self.chrome.wait()
        if self.app:
            self.stop()

    def fill_cabinet(self):
        db, now = sqlite3.connect(self.db), int(time.time() * 1000)

        def insert(table, **values):
            for _, name, kind, required, default, key in db.execute(f'PRAGMA table_info({table})').fetchall():
                if required and default is None and not key:
                    values.setdefault(name, picture(1) if kind == 'BLOB' else 0 if kind in ('INTEGER', 'REAL') else '')
            db.execute(f"INSERT INTO {table} ({','.join(values)}) VALUES ({','.join('?' * len(values))})", list(values.values()))

        db.execute('UPDATE home SET ready = 1')
        place, = db.execute('SELECT id FROM place LIMIT 1').fetchone()
        shelf, = db.execute('SELECT id FROM shelf LIMIT 1').fetchone()
        for i in (1, 2, 3):
            insert('photo', id=i, direction='in', upload_hash=f'h{i}', state='done' if i < 3 else 'ready', shelf=shelf, created_at=now)
        insert('drink', id=1, photo_id=1, maker='Testhuset', name='Prøve XO', kind='cognac or brandy', level=3, level_at=now, place_id=place)
        insert('bottle', id=1, producer='Testgården', wine='Prøvevin', vintage=2020, shelf=shelf, photo_id=2, in_cabinet=1)
        insert('event', id=1, at=now, kind='in', bottle_id=1, photo_id=2, token='t1')
        db.commit()
        db.close()

    def connect(self):
        bench = self

        class Between(http.server.BaseHTTPRequestHandler):
            protocol_version = 'HTTP/1.1'

            def log_message(self, *_):
                pass

            def go(self):
                body = self.rfile.read(int(self.headers.get('Content-Length') or 0))
                bench.posts += self.command == 'POST'
                if not self.path.startswith('/static'):
                    time.sleep(bench.delay)
                if bench.answer and (self.headers.get('X-Save') or bench.answer == 302 and self.command == 'POST'):
                    status, data = bench.answer, b''
                    heads = [('Location', 'https://login.example/')] if status == 302 else []
                else:
                    left_out = {'host', 'connection'} | ({'accept-encoding'} if bench.refresh else set())
                    sent = {k: v for k, v in self.headers.items() if k.lower() not in left_out}
                    app = http.client.HTTPConnection('127.0.0.1', bench.port, timeout=30)
                    app.request(self.command, self.path, body, {**sent, 'Host': f'127.0.0.1:{bench.port}'})
                    r = app.getresponse()
                    status, heads, data = r.status, r.getheaders(), r.read()
                    app.close()
                    bench.compressed += r.getheader('Content-Encoding') == 'gzip'
                    if self.path.startswith('/photo/'):
                        bench.asked.append(status)
                    if bench.refresh and self.path == '/annet/1':
                        data = data.replace(b'<head>', b'<head><meta http-equiv="refresh" content="2">', 1)
                try:
                    self.send_response(status)
                    for name, value in heads:
                        if bench.age is not None:
                            value = value.replace('max-age=86400', f'max-age={bench.age}')
                        if name.lower() not in ('content-length', 'transfer-encoding', 'connection', 'date'):
                            self.send_header(name, value)
                    if status not in (204, 304):
                        self.send_header('Content-Length', str(len(data)))
                    self.end_headers()
                    self.wfile.write(data)
                except OSError:
                    pass  # Chrome gave up on it
            do_GET = do_POST = go

        server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Between)
        server.daemon_threads = True
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.address = f'http://127.0.0.1:{server.server_port}'

    def open_chrome(self):
        profile = self.folder + '/chrome'
        installed = shutil.which('google-chrome')
        command = [installed] if installed else ['flatpak', 'run', '--filesystem=' + self.folder, 'com.google.Chrome']
        with open(self.folder + '/chrome.log', 'w') as log:
            self.chrome = subprocess.Popen(command + ['--headless=new', '--no-first-run', '--user-data-dir=' + profile, '--remote-debugging-port=0',
                                                      '--enable-features=CacheControlNoStoreEnterBackForwardCache', 'about:blank'],
                                           stdout=log, stderr=log)
        for _ in range(200):
            try:
                port = open(profile + '/DevToolsActivePort').readline().strip()
                pages = [p for p in json.load(urllib.request.urlopen(f'http://127.0.0.1:{port}/json', timeout=2)) if p['type'] == 'page']
                self.tab = Tab(pages[0]['webSocketDebuggerUrl'].replace('localhost', '127.0.0.1'))
                break
            except (OSError, IndexError, ValueError):
                time.sleep(.1)
        else:
            sys.exit('Chrome does not start:\n' + open(self.folder + '/chrome.log').read())
        self.js = self.tab.js
        self.tab.call('Page.enable')
        self.tab.call('Network.enable')
        self.tab.call('Emulation.setDeviceMetricsOverride', width=412, height=915, deviceScaleFactor=1.5, mobile=True)
        # Chrome holds back questions while it changes page, so watch() writes down what the page looks like meanwhile.
        self.tab.call('Page.addScriptToEvaluateOnNewDocument', source='''
            window.alert = (text) => { window.told = text; };
            window.watch = () => {
              const start = performance.now(), log = [];
              setInterval(() => {
                const line = document.querySelector(".wait");
                log.push([Math.round(performance.now() - start), document.querySelectorAll(".pressed").length, !line.hidden, line.textContent.trim()]);
                sessionStorage.setItem("log", JSON.stringify(log));
              }, 50);
            };''')

    # What is on the page.
    def path(self): return self.js('document.readyState === "complete" && location.pathname + location.search + location.hash')
    def has(self, text): return lambda: text in (self.js('document.body.innerText') or '')
    def line(self): return self.js('!document.querySelector(".wait").hidden')
    def pressed(self): return self.js('document.querySelectorAll(".pressed").length')
    def told(self): return (self.js('window.told') or '')[:len(NO_ANSWER)]
    def field(self, form, name): return f'document.querySelector({json.dumps(form)}).elements[{json.dumps(name)}]'
    def value(self, form, name): return lambda: self.js(self.field(form, name) + '.value')

    def seen(self, ms):
        """What watch() saw that long after it began."""
        log = json.loads(self.js('sessionStorage.getItem("log")') or '[]')
        return min(log, key=lambda row: abs(row[0] - ms))[1:] if log and log[-1][0] >= ms - 100 else None

    # What a person does.
    def tap(self, css): self.js(f'document.querySelector({json.dumps(css)}).click()')
    def fill(self, form, name, value): self.js(f'{self.field(form, name)}.value = {json.dumps(value)}')

    def go(self, path):
        self.tab.call('Page.navigate', url=self.address + path)
        self.at(path)

    def at(self, path):
        until(self.path, path)
        time.sleep(.2)

    def follow(self, *paths):
        self.go(paths[0])
        for path in paths[1:]:
            self.tap(f'a[href="{path}"]')
            self.at(path)

    def back(self):
        time.sleep(.3)
        self.js('history.back()')

    def save(self, form):
        self.js(f'(f => f.requestSubmit(f.querySelector("button:not([type=button]):not([disabled])")))(document.querySelector({json.dumps(form)}))')

    def check(self, name, got, want=True, seconds=8):
        """Compares, and gives a question time to get the right answer."""
        got = until(got, want, seconds) if callable(got) else got
        self.failed += got != want
        print('ok  ' if got == want else 'FAIL', name, '' if got == want else f': got {got!r}, want {want!r}', flush=True)


def until(ask, want, seconds=8):
    end = time.time() + seconds
    while (got := ask()) != want and time.time() < end:
        time.sleep(.05)
    return got


def bottle(b):
    """Saving on the page of a bottle under Annet."""
    b.follow('/annet', '/annet/1')
    b.check('the pages are compressed on the way', b.compressed >= 2)
    b.fill(DRINK, 'size', '70')
    b.save(DRINK)
    b.check('saved', b.has('70 cl'))
    b.check('on the same page', b.path, '/annet/1')
    b.back()
    b.check('one back is the list', b.path, '/annet', 3)
    b.check('which shows the new size', b.has('70 cl'), True, 3)
    b.follow('/annet', '/annet/1')
    for size in ('37.5', '18,7', '99 cl'):
        b.fill(DRINK, 'size', size)
        b.save(DRINK)
        b.check('saved ' + size, b.has(size.removesuffix(' cl').replace('.', ',') + ' cl'))
        time.sleep(.3)
    for wrong in ('375 ml', '3,7,5', 'stor'):
        b.fill(DRINK, 'size', wrong)
        b.check('the page refuses ' + wrong, b.js(b.field(DRINK, 'size') + '.checkValidity()'), False)
    b.back()
    b.check('one back after three saves', b.path, '/annet', 3)
    b.check('which shows the last', b.has('99 cl'), True, 3)
    levels = '[...document.querySelectorAll(\'form[action="/annet/1/igjen"] button\')]'
    b.follow('/annet', '/annet/1')
    b.js(levels + '.find((l) => l.textContent.includes("Halv")).click()')
    b.check('the button that was tapped is what is saved',
            lambda: b.js(levels + '.find((l) => l.getAttribute("aria-pressed") === "true").textContent.includes("Halv")'))
    b.back()
    b.check('and one back', b.path, '/annet', 3)


def wine(b):
    """Saving on a page for editing, and a save that leads to a place on the page."""
    b.follow('/', '/wine/1', '/bottle/1')
    b.fill(BOTTLE, 'wine', 'Nytt navn')
    b.save(BOTTLE)
    b.check('saved, and shown', b.has('Nytt navn'))
    b.check('on the page of the wine', b.path, '/wine/1')
    b.back()
    b.check('one back is Flasker', b.path, '/', 3)
    b.check('which shows the new name', b.has('Nytt navn'), True, 3)
    b.follow('/', '/wine/1')
    b.save(WISH)
    b.check('a wish leads to its place on the page', b.path, '/wine/1#kjop')
    b.check('and the page is new', lambda: b.js('document.querySelector("#kjop").innerText.includes("andlelist")'))
    time.sleep(.3)
    b.tap('a[href="/bottle/1"]')
    b.at('/bottle/1')
    b.fill(BOTTLE, 'wine', 'Etter ønske')
    b.save(BOTTLE)
    b.check('edited after a wish', b.has('Etter ønske'))
    b.back()
    b.check('one back, with a place on the page behind', b.path, '/', 3)
    b.follow('/', '/photo/3')
    b.fill(INTAKE, 'wine', 'Rett inn')
    b.save(INTAKE)
    b.check('a new bottle leads to its receipt', lambda: (b.path() or '').startswith('/event/'))
    b.check('which has the name', b.has('Rett inn'))
    b.back()
    b.check('one back is Flasker, and not the receipt again', b.path, '/', 3)
    b.go('/history')
    b.go('/bottle/1')
    b.fill(BOTTLE, 'wine', 'Fra siste')
    b.save(BOTTLE)
    b.check('edited from another page', b.path, '/wine/1')
    b.back()
    b.check('one back skips the page for editing', b.path, '/history', 3)
    b.go('/?sort=pris')
    b.go('/priser')
    b.js('''(price => { price.value = "321"; price.dispatchEvent(new Event("change", { bubbles: true })); })
        (document.querySelector("form[data-each] input[name=p1]"))''')
    b.check('a price saves itself', b.has('Lagret'))
    b.back()
    b.check('the list behind has the new price', b.has('321'), True, 3)


def refused(b):
    """A form that is refused, a connection that is gone, a login that has run out and a broken server."""
    b.follow('/annet', '/annet/1')
    b.fill(DRINK, 'maker', 'Skrevet navn')
    b.fill(DRINK, 'age', '999')
    b.js(f'document.querySelector({json.dumps(DRINK)}).noValidate = true')
    b.save(DRINK)
    b.check('refused says so', lambda: b.js('!!document.querySelector("#refused")'))
    b.tap('#refused')
    b.check('what was typed is back', b.value(DRINK, 'maker'), 'Skrevet navn')
    b.at('/annet/1')
    b.fill(DRINK, 'age', '12')
    b.save(DRINK)
    b.check('corrected and saved', b.has('12 år'))
    b.back()
    b.check('one back after that', b.path, '/annet', 3)
    b.check('the list is new', b.has('Skrevet navn'), True, 3)

    def offline(on):
        b.tab.call('Network.emulateNetworkConditions', offline=on, latency=0, downloadThroughput=-1, uploadThroughput=-1)
    b.follow('/annet', '/annet/1')
    b.fill(DRINK, 'size', '20')
    offline(True)
    b.save(DRINK)
    b.check('no connection is said', b.told, NO_ANSWER)
    b.check('the text is still there', b.value(DRINK, 'size'), '20')
    b.check('no line, nothing pressed', (b.line(), b.pressed()), (False, 0))
    offline(False)
    b.save(DRINK)
    b.check('and it can be sent again', b.has('20 cl'))
    time.sleep(.3)
    b.answer, b.posts = 302, 0
    b.fill(DRINK, 'size', '23')
    b.js('window.old = true')
    b.save(DRINK)
    b.check('the login has run out: the page is loaded again, for the login', lambda: b.js('!window.old && document.readyState'), 'complete')
    b.check('the text is still there', b.value(DRINK, 'size'), '23')
    b.check('it was sent once', b.posts, 1)
    b.answer = None
    b.save(DRINK)
    b.check('and it can be saved', b.has('23 cl'))
    time.sleep(.3)
    b.answer, b.posts = 502, 0
    b.fill(DRINK, 'size', '24')
    b.save(DRINK)
    b.check('a broken server is said', b.told, NO_ANSWER)
    b.check('and nothing is sent twice', b.posts, 1)


def slow(b):
    """The line, double taps, and a link while something is saved."""
    b.follow('/annet', '/annet/1')
    b.delay, b.posts = 2, 0
    b.fill(DRINK, 'size', '21')
    b.save(DRINK)
    b.save(DRINK)
    b.check('pressed at once, no line yet', (b.pressed(), b.line()), (1, False))
    b.check('then the line', b.line, True, 1.5)
    b.check('saved', b.has('21 cl'))
    b.check('two taps, one request', b.posts, 1)
    b.check('the line is gone', (b.line(), b.pressed()), (False, 0))
    b.go('/annet')
    b.js('watch(); document.querySelector(\'a.tab[href="/"]\').click()')
    b.at('/')
    b.check('a link is pressed, no line yet', b.seen(200), [1, False, ''])
    b.check('the line for a link', b.seen(1200), [1, True, ''])
    b.check('gone on the next page', (b.line(), b.pressed()), (False, 0))
    b.go('/annet')
    b.js('''watch(); document.querySelector('a.tab[href="/"]').click();
        setTimeout(() => document.querySelector('a[href="/annet/1"]').click(), 1000)''')
    b.at('/annet/1')
    b.check('another link: one is pressed', b.seen(1200), [1, False, ''])
    b.check('and the line comes again', b.seen(2000), [1, True, ''])
    b.delay = 1.5
    b.fill(DRINK, 'size', '22')
    b.save(DRINK)
    time.sleep(.3)
    b.tap('a.tab[href="/"]')
    b.check('a link wins over a save', b.path, '/')
    time.sleep(2)
    b.check('and stays', b.path, '/')
    b.delay = 0
    b.go('/annet/1')
    b.check('the save is kept', b.has('22 cl'))


def slower(b):
    """Ten seconds, two saves at once, and a page that refreshes itself."""
    b.go('/annet')
    b.delay = 12
    b.js('watch(); document.querySelector(\'a.tab[href="/"]\').click()')
    until(b.path, '/', 16)
    b.check('no words after nine seconds', b.seen(9000), [1, True, ''])
    b.check('words after ten', b.seen(10500), [1, True, SLOW_WORDS])
    b.delay = 0
    b.go('/wine/1')
    b.delay, b.answer, b.posts = 1.2, 502, 0
    window, keep = 'form[action="/bottle/1/vindu"]', 'form[action="/bottle/1/spar"]'
    b.js(f'document.querySelector({json.dumps(window)}).querySelector("input:not([type=hidden])").value = "2030"')
    b.save(window)
    b.save(keep)
    b.check('a failure is said with two saves at once', b.told, NO_ANSWER)
    b.check('one was sent', b.posts, 1)
    b.delay, b.answer, b.refresh = 0, None, True
    b.go('/annet/1')
    b.delay, b.posts = 3, 0
    # Two taps while the refresh is on its way.
    b.js(f'''(form => {{
        const tap = () => {{ form.elements.size.value = "44"; form.requestSubmit(form.querySelector("button")); }};
        navigation.addEventListener("navigate", (e) => {{ if (!e.formData) {{ setTimeout(tap, 100); setTimeout(tap, 600); }} }}, {{ once: true }});
        }})(document.querySelector({json.dumps(DRINK)}))''')
    until(lambda: b.posts > 0, True)
    time.sleep(4)
    b.delay, b.refresh = 0, False
    b.check('saved on a page that refreshes itself', b.has('44 cl'))
    b.check('two taps there, one request', b.posts, 1)


def photos(b):
    """A photo that the phone has is shown at once, and asked about in the background when it is old."""
    width = lambda: b.js('document.querySelector(\'img[src^="/photo/1/thumb"]\')?.naturalWidth')
    b.go('/annet')
    b.check('the photo', width, 1)
    b.go('/')
    b.asked.clear()
    b.go('/annet')
    b.check('again', width, 1)
    b.check('and nobody was asked', b.asked, [])
    b.age = 1  # a day, for this test. The browser gets it with the photo, so it is fetched once more
    b.tab.call('Network.clearBrowserCache')
    b.go('/')
    b.go('/annet')
    b.check('fetched once more', width, 1)
    b.go('/')
    time.sleep(1.2)
    b.asked.clear()
    b.go('/annet')
    b.check('the old one is shown', width, 1)
    b.check('and asked about: the same', lambda: b.asked, [304])
    b.go('/')
    db = sqlite3.connect(b.db)  # as after a restored backup, when a number belongs to another photo
    db.execute('UPDATE photo SET thumb = ? WHERE id = 1', [picture(2)])
    db.commit()
    db.close()
    time.sleep(1.2)
    b.asked.clear()
    b.go('/annet')
    b.check('the old one once more', width, 1)
    b.check('and asked about: another', lambda: b.asked, [200])
    b.go('/')
    b.go('/annet')
    b.check('the next time it is the new one', width, 2)


PARTS = {f.__name__: f for f in (bottle, wine, refused, slow, slower, photos)}


def alone(binary, name):
    with tempfile.TemporaryDirectory(prefix='vinskap-', ignore_cleanup_errors=True) as folder:
        b = Bench(binary, folder)
        try:
            PARTS[name](b)
        finally:
            b.close()
    return b.failed


def main():
    running = []

    def stop(*_):  # so that Chrome and the app are closed, also those of the parts
        for part in running:
            part.terminate()
        sys.exit('stopped')
    signal.signal(signal.SIGTERM, stop)
    binary, names = os.path.abspath(sys.argv[1]), sys.argv[2:]
    if len(names) == 1:
        return alone(binary, names[0])

    def run(name):
        part = subprocess.Popen([sys.executable, __file__, binary, name], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        running.append(part)
        print(f'{name}: {PARTS[name].__doc__}\n{part.communicate()[0]}', flush=True)
        return part.returncode != 0
    with ThreadPoolExecutor(2) as pool:  # more at a time disturbs the clocks
        failed = sum(pool.map(run, names or PARTS))
    print('parts that failed:', failed)
    return failed


if __name__ == '__main__':
    sys.exit(bool(main()))
