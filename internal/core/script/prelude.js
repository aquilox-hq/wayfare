// Runs before every script: what it can use besides what Go hands in.
// Go gives it __input (JSON), __log, __test, __body (the response's body,
// read only when it is asked for) and the __v* functions for variables.
(function (global) {
    const input = JSON.parse(__input);

    // ---- values -----------------------------------------------------------

    function show(value) {
        if (typeof value === 'string') return JSON.stringify(value);
        if (typeof value === 'function') return '[Function]';
        try {
            const text = JSON.stringify(value);
            return text === undefined ? String(value) : text;
        } catch (e) {
            return String(value);
        }
    }

    function plain(value) {
        return typeof value === 'string' ? value : show(value);
    }

    function kind(value) {
        return Object.prototype.toString.call(value).slice(8, -1).toLowerCase();
    }

    function same(a, b) {
        if (a === b || (a !== a && b !== b)) return true;
        if (typeof a !== 'object' || typeof b !== 'object' || a === null || b === null) return false;
        if (kind(a) !== kind(b)) return false;
        if (kind(a) === 'date') return a.getTime() === b.getTime();
        const keys = Object.keys(a);
        if (keys.length !== Object.keys(b).length) return false;
        return keys.every((key) => Object.prototype.hasOwnProperty.call(b, key) && same(a[key], b[key]));
    }

    function walk(value, path) {
        let at = value;
        for (const part of path) {
            if (at === null || at === undefined || !(part in Object(at))) return {found: false};
            at = at[part];
        }
        return {found: true, value: at};
    }

    function isEmpty(value) {
        if (typeof value === 'string' || Array.isArray(value)) return value.length === 0;
        if (value !== null && typeof value === 'object') return Object.keys(value).length === 0;
        return false;
    }

    function pattern(value) {
        return value instanceof RegExp ? value : new RegExp(value);
    }

    // ---- assertions: expect(value), in the style of Chai --------------------

    const proto = {};

    function assertion(actual, flags) {
        const made = Object.create(proto);
        made.__actual = actual;
        made.__flags = flags;
        return made;
    }

    const derive = (self, change) => assertion(self.__actual, Object.assign({}, self.__flags, change));

    // check throws unless the answer is the one that was asked for
    function check(self, ok, what) {
        const negated = !!self.__flags.not;
        if (!!ok === negated) {
            throw new Error('expected ' + show(self.__actual) + (negated ? ' not to ' : ' to ') + what);
        }
    }

    // words that join a sentence and do nothing
    ['to', 'be', 'been', 'is', 'that', 'which', 'and', 'has', 'have', 'with', 'at', 'of', 'same', 'but', 'does', 'still', 'also'].forEach((word) => {
        Object.defineProperty(proto, word, {get() { return this; }});
    });

    // words that change what follows
    [['not', 'not'], ['deep', 'deep'], ['any', 'any'], ['all', 'all'], ['nested', 'nested'], ['own', 'own']].forEach(([word, flag]) => {
        Object.defineProperty(proto, word, {get() { return derive(this, {[flag]: flag === 'not' ? !this.__flags.not : true}); }});
    });

    // words that are the check itself
    function is(name, test, what) {
        Object.defineProperty(proto, name, {get() { check(this, test(this.__actual), what); return this; }});
    }
    is('ok', (v) => !!v, 'be truthy');
    is('true', (v) => v === true, 'be true');
    is('false', (v) => v === false, 'be false');
    is('null', (v) => v === null, 'be null');
    is('undefined', (v) => v === undefined, 'be undefined');
    is('NaN', (v) => v !== v, 'be NaN');
    is('exist', (v) => v !== null && v !== undefined, 'exist');
    is('empty', isEmpty, 'be empty');

    // a word that is a check when called and a chain word when not, such as
    // include and length: the result is a function that stands in for the chain
    function chainable(names, flag, call) {
        names.forEach((name) => {
            Object.defineProperty(proto, name, {
                get() {
                    const next = derive(this, {[flag]: true});
                    const f = function () { return call.apply(next, arguments); };
                    Object.setPrototypeOf(f, next);
                    return f;
                },
            });
        });
    }

    const named = (names, fn) => names.forEach((name) => { proto[name] = fn; });

    function included(self, item) {
        const actual = self.__actual;
        const deep = self.__flags.deep;
        if (typeof actual === 'string') return typeof item === 'string' && actual.indexOf(item) !== -1;
        if (Array.isArray(actual)) return actual.some((x) => (deep ? same(x, item) : x === item));
        if (actual !== null && typeof actual === 'object' && item !== null && typeof item === 'object') {
            return Object.keys(item).every((key) => key in actual && (deep ? same(actual[key], item[key]) : actual[key] === item[key]));
        }
        return false;
    }
    chainable(['include', 'includes', 'contain', 'contains'], 'contains', function (item) {
        check(this, included(this, item), 'include ' + show(item));
        return this;
    });

    // a number from the value, or from its length after .length
    const number = (self) => (self.__flags.length ? (self.__actual === null || self.__actual === undefined ? undefined : self.__actual.length) : self.__actual);
    const be = (self, text) => (self.__flags.length ? 'have a length ' + text : 'be ' + text);

    chainable(['length', 'lengthOf'], 'length', function (n) {
        check(this, this.__actual !== null && this.__actual !== undefined && this.__actual.length === n, 'have a length of ' + n);
        return this;
    });

    named(['equal', 'equals', 'eq'], function (expected) {
        const ok = this.__flags.deep ? same(this.__actual, expected) : this.__actual === expected || (this.__actual !== this.__actual && expected !== expected);
        check(this, ok, (this.__flags.deep ? 'deeply equal ' : 'equal ') + show(expected));
        return this;
    });
    named(['eql', 'eqls'], function (expected) {
        check(this, same(this.__actual, expected), 'deeply equal ' + show(expected));
        return this;
    });
    named(['above', 'gt', 'greaterThan'], function (n) { check(this, number(this) > n, be(this, 'above ' + n)); return this; });
    named(['below', 'lt', 'lessThan'], function (n) { check(this, number(this) < n, be(this, 'below ' + n)); return this; });
    named(['least', 'gte'], function (n) { check(this, number(this) >= n, be(this, 'at least ' + n)); return this; });
    named(['most', 'lte'], function (n) { check(this, number(this) <= n, be(this, 'at most ' + n)); return this; });
    named(['within'], function (low, high) { check(this, number(this) >= low && number(this) <= high, be(this, 'within ' + low + '..' + high)); return this; });
    named(['closeTo', 'approximately'], function (expected, delta) {
        check(this, Math.abs(this.__actual - expected) <= delta, 'be close to ' + expected + ' +/- ' + delta);
        return this;
    });
    named(['a', 'an'], function (type) {
        check(this, kind(this.__actual) === String(type).toLowerCase(), 'be a ' + type);
        return this;
    });
    named(['instanceof', 'instanceOf'], function (type) {
        check(this, this.__actual instanceof type, 'be an instance of ' + (type && type.name));
        return this;
    });
    named(['oneOf'], function (list) {
        check(this, Array.isArray(list) && list.some((x) => same(x, this.__actual)), 'be one of ' + show(list));
        return this;
    });
    named(['match', 'matches'], function (re) {
        check(this, pattern(re).test(String(this.__actual)), 'match ' + String(re));
        return this;
    });
    named(['string'], function (text) {
        check(this, typeof this.__actual === 'string' && this.__actual.indexOf(text) !== -1, 'contain the string ' + show(text));
        return this;
    });
    named(['satisfy', 'satisfies'], function (fn) {
        check(this, !!fn(this.__actual), 'satisfy the function');
        return this;
    });
    named(['property'], function (name, value) {
        const found = walk(this.__actual, this.__flags.nested ? String(name).split('.') : [name]);
        let ok = found.found;
        if (arguments.length > 1) ok = ok && (this.__flags.deep ? same(found.value, value) : found.value === value);
        check(this, ok, 'have the property ' + show(name) + (arguments.length > 1 ? ' of ' + show(value) : ''));
        // what follows is about the property's value
        return found.found ? assertion(found.value, {}) : this;
    });
    named(['keys', 'key'], function () {
        const list = arguments.length === 1 && Array.isArray(arguments[0]) ? arguments[0] : Array.prototype.slice.call(arguments);
        const have = Object.keys(Object(this.__actual));
        const present = list.filter((k) => have.indexOf(k) !== -1);
        let ok;
        if (this.__flags.any) ok = present.length > 0;
        else if (this.__flags.contains) ok = present.length === list.length;
        else ok = present.length === list.length && have.length === list.length;
        check(this, ok, 'have ' + (this.__flags.any ? 'any' : 'all') + ' of the keys ' + show(list));
        return this;
    });
    named(['members'], function (list) {
        const actual = this.__actual;
        const has = (from, x) => from.some((y) => (this.__flags.deep ? same(x, y) : x === y));
        const ok = Array.isArray(actual) && Array.isArray(list)
            && list.every((x) => has(actual, x))
            && (this.__flags.contains || actual.every((x) => has(list, x)));
        check(this, ok, (this.__flags.contains ? 'include' : 'have') + ' the members ' + show(list));
        return this;
    });
    named(['throw', 'throws', 'Throw'], function (expected) {
        let error;
        let threw = false;
        try { this.__actual(); } catch (e) { threw = true; error = e; }
        let ok = threw;
        if (threw && typeof expected === 'string') ok = String(error && error.message).indexOf(expected) !== -1;
        else if (threw && expected instanceof RegExp) ok = expected.test(String(error && error.message));
        else if (threw && typeof expected === 'function') ok = error instanceof expected;
        check(this, ok, 'throw' + (expected === undefined ? '' : ' ' + String(expected)));
        return this;
    });

    // the same checks, as Jest names them
    proto.toBe = function (expected) { check(this, Object.is(this.__actual, expected), 'be ' + show(expected)); return this; };
    proto.toEqual = function (expected) { check(this, same(this.__actual, expected), 'equal ' + show(expected)); return this; };
    proto.toContain = function (item) { check(this, included(this, item), 'contain ' + show(item)); return this; };
    proto.toMatch = function (re) { check(this, pattern(re).test(String(this.__actual)), 'match ' + String(re)); return this; };
    proto.toHaveProperty = function (path) {
        check(this, walk(this.__actual, String(path).split('.')).found, 'have the property ' + show(path));
        return this;
    };
    proto.toBeGreaterThan = function (n) { check(this, this.__actual > n, 'be greater than ' + n); return this; };
    proto.toBeLessThan = function (n) { check(this, this.__actual < n, 'be less than ' + n); return this; };

    const expect = (actual) => assertion(actual, {});
    expect.fail = (message) => { throw new Error(message || 'expect.fail()'); };

    // ---- tests ------------------------------------------------------------

    function wrapped(fn) {
        // a test written with a done callback, which can only be called at once
        if (typeof fn === 'function' && fn.length > 0) {
            return () => {
                let failure;
                fn((error) => { if (error) failure = error; });
                if (failure) throw failure;
            };
        }
        return fn;
    }
    const test = (name, fn) => __test(String(name), wrapped(fn), false);
    test.skip = (name, fn) => __test(String(name), wrapped(fn), true);

    // ---- console ----------------------------------------------------------

    const say = (level) => (...args) => __log(level, args.map((a) => (typeof a === 'string' ? a : show(a))).join(' '));
    const console = {log: say('log'), info: say('info'), warn: say('warn'), error: say('error'), debug: say('debug')};

    // ---- variables --------------------------------------------------------

    function scope(name) {
        return {
            get: (key) => __vget(name, String(key)),
            set: (key, value) => { __vset(name, String(key), plain(value)); },
            unset: (key) => { __vunset(name, String(key)); },
            has: (key) => __vget(name, String(key)) !== undefined,
            clear: () => { __vclear(name); },
            toObject: () => __vall(name),
        };
    }
    const order = ['local', 'environment', 'collection', 'globals'];
    const scopes = {};
    order.forEach((name) => { scopes[name] = scope(name); });

    function resolve(key) {
        for (const name of order) {
            const value = scopes[name].get(key);
            if (value !== undefined) return value;
        }
        return undefined;
    }
    function replaceIn(text) {
        return String(text).replace(/\{\{\s*([^{}]*?)\s*\}\}/g, (written, key) => {
            const value = resolve(key);
            return value === undefined ? written : value;
        });
    }
    const variables = {
        get: resolve,
        has: (key) => resolve(key) !== undefined,
        set: scopes.local.set,
        unset: scopes.local.unset,
        clear: scopes.local.clear,
        replaceIn,
        toObject: () => Object.assign({}, scopes.globals.toObject(), scopes.collection.toObject(), scopes.environment.toObject(), scopes.local.toObject()),
    };

    // ---- headers, cookies, request ----------------------------------------

    function headerList(pairs) {
        const find = (name) => pairs.filter((h) => h.key.toLowerCase() === String(name).toLowerCase());
        return {
            get: (name) => {
                const found = find(name);
                return found.length ? found.map((h) => h.value).join(', ') : undefined;
            },
            has: (name) => find(name).length > 0,
            toObject: () => pairs.reduce((all, h) => Object.assign(all, {[h.key]: h.value}), {}),
            all: () => pairs.map((h) => ({key: h.key, value: h.value})),
        };
    }

    function cookieList(items) {
        const live = items.filter((c) => !c.removed);
        const find = (name) => live.filter((c) => c.name === name).pop();
        return {
            get: (name) => (find(name) ? find(name).value : undefined),
            has: (name) => !!find(name),
            toObject: () => live.reduce((all, c) => Object.assign(all, {[c.name]: c.value}), {}),
            all: () => live.map((c) => ({name: c.name, value: c.value, domain: c.domain, path: c.path})),
        };
    }

    const sent = input.request;
    function address(url) {
        const parts = /^(?:([a-z][a-z0-9+.-]*):\/\/)?([^\/?#]*)([^?#]*)(?:\?([^#]*))?/i.exec(url) || [];
        return {
            protocol: parts[1] || '',
            host: parts[2] || '',
            path: parts[3] || '',
            query: parts[4] || '',
            toString: () => url,
        };
    }
    const request = {
        method: sent.method,
        url: address(sent.url),
        headers: headerList(sent.headers),
        body: {mode: sent.body ? 'raw' : undefined, raw: sent.body, toString: () => sent.body},
    };

    // ---- the response, after the request has been sent --------------------

    const noResponse = new Proxy({}, {
        get() { throw new Error('There is no response yet: use it in the After response script.'); },
    });

    let response = noResponse;
    let pmResponse = noResponse;
    let cookies = cookieList([]);

    if (input.response) {
        const r = input.response;
        const headers = headerList(r.headers);
        cookies = cookieList(r.cookies);
        // The body is read from Go the first time it is asked for: a script that
        // checks only the status or a header runs whatever the body's size.
        let read;
        const text = () => (read === undefined ? (read = __body()) : read);
        const json = () => JSON.parse(text());

        const code = r.status;
        // pm.response.to.have.status(200), .to.be.ok, .to.not.be.error and the like
        const checks = (negated) => {
            const to = {be: {}, have: {}};
            const verdict = (ok, what) => {
                if (!!ok === negated) {
                    throw new Error('expected the response ' + (negated ? 'not ' : '') + 'to ' + what + ' (it is ' + r.line + ')');
                }
                return to;
            };
            const statusIs = (name, ok, what) => Object.defineProperty(to.be, name, {get() { return verdict(ok(), 'be ' + what); }});
            to.have.status = (expected) => verdict(typeof expected === 'number' ? code === expected : r.statusText === expected, 'have the status ' + show(expected));
            to.have.header = (name, value) => {
                const got = headers.get(name);
                return verdict(got !== undefined && (value === undefined || got === value), 'have the header ' + name + (value === undefined ? '' : ' of ' + show(value)));
            };
            to.have.body = (expected) => verdict(
                expected instanceof RegExp ? expected.test(text()) : expected === undefined ? r.size > 0 : text() === expected,
                'have the body ' + String(expected),
            );
            to.have.jsonBody = (path, value) => {
                let body;
                try { body = json(); } catch (e) { return verdict(false, 'have a JSON body'); }
                if (path === undefined) return verdict(true, 'have a JSON body');
                const found = walk(body, String(path).split('.'));
                return verdict(found.found && (value === undefined || same(found.value, value)), 'have ' + path + (value === undefined ? '' : ' of ' + show(value)) + ' in its JSON body');
            };
            statusIs('ok', () => code === 200, 'ok (200)');
            statusIs('success', () => code >= 200 && code < 300, 'a success (2xx)');
            statusIs('info', () => code >= 100 && code < 200, 'informational (1xx)');
            statusIs('redirection', () => code >= 300 && code < 400, 'a redirection (3xx)');
            statusIs('clientError', () => code >= 400 && code < 500, 'a client error (4xx)');
            statusIs('serverError', () => code >= 500 && code < 600, 'a server error (5xx)');
            statusIs('error', () => code >= 400 && code < 600, 'an error (4xx or 5xx)');
            statusIs('accepted', () => code === 202, 'accepted (202)');
            statusIs('badRequest', () => code === 400, 'a bad request (400)');
            statusIs('unauthorized', () => code === 401, 'unauthorized (401)');
            statusIs('forbidden', () => code === 403, 'forbidden (403)');
            statusIs('notFound', () => code === 404, 'not found (404)');
            statusIs('rateLimited', () => code === 429, 'rate limited (429)');
            statusIs('withBody', () => r.size > 0, 'with a body');
            statusIs('json', () => { try { json(); return true; } catch (e) { return false; } }, 'JSON');
            if (!negated) to.not = checks(true);
            return to;
        };
        const to = checks(false);

        response = {
            status: code,
            statusText: r.statusText,
            get body() { return text(); },
            time: r.time,
            size: r.size,
            headers,
            cookies,
            text,
            json,
            to,
        };

        pmResponse = {
            code,
            status: r.statusText,
            reason: () => r.statusText,
            headers,
            cookies,
            text,
            json,
            responseTime: r.time,
            responseSize: r.size,
            to,
        };
    }

    // ---- what the script gets ---------------------------------------------

    const wa = {
        test,
        expect,
        info: {eventName: input.event},
        variables,
        environment: scopes.environment,
        collectionVariables: scopes.collection,
        globals: scopes.globals,
        request,
        response,
        cookies,
    };

    // Postman's names for the same things, so that its scripts run
    const pm = {
        test,
        expect,
        info: {eventName: input.event},
        variables,
        environment: scopes.environment,
        collectionVariables: scopes.collection,
        globals: scopes.globals,
        request,
        response: pmResponse,
        cookies,
        sendRequest: () => { throw new Error('pm.sendRequest is not supported: a script cannot send requests.'); },
        setNextRequest: () => {},
    };

    Object.assign(global, {console, wa, pm});
})(globalThis);
