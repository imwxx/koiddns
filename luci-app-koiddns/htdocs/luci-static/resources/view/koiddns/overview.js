'use strict';
'require view';
'require form';
'require fs';
'require rpc';
'require uci';
'require ui';

const callServiceList = rpc.declare({
	object: 'service',
	method: 'list',
	params: ['name'],
	expect: { '': {} }
});

const callInitAction = rpc.declare({
	object: 'rc',
	method: 'init',
	params: ['name', 'action'],
	expect: { result: false }
});

function getServiceStatus() {
	return L.resolveDefault(callServiceList('koiddns'), {}).then(function (res) {
		try {
			return !!res.koiddns.instances.koiddns.running;
		} catch (e) {
			return false;
		}
	});
}

return view.extend({
	load: function () {
		return Promise.all([
			uci.load('koiddns'),
			getServiceStatus()
		]);
	},

	render: function (data) {
		const isRunning = data[1];
		let m, s, o;

		m = new form.Map('koiddns', _('KoidDNS'),
			_('Dynamic DNS client for Aliyun and Tencent Cloud. Use Providers and Domains menus to add or edit records.'));

		s = m.section(form.NamedSection, 'main', 'main', _('General Settings'));
		s.addremove = false;

		o = s.option(form.DummyValue, '_status', _('Status'));
		o.rawhtml = true;
		o.cfgvalue = function () {
			return isRunning
				? '<strong style="color:var(--success-color-high)">' + _('Running') + '</strong>'
				: '<strong style="color:var(--error-color-high)">' + _('Not running') + '</strong>';
		};

		o = s.option(form.Flag, 'enabled', _('Enable'));
		o.rmempty = false;
		o.default = '1';

		o = s.option(form.Value, 'execution_cycle_minutes', _('Update interval (minutes)'));
		o.datatype = 'uinteger';
		o.default = '5';
		o.rmempty = false;

		o = s.option(form.Button, '_restart', _('Restart service'));
		o.inputstyle = 'reload';
		o.inputtitle = _('Restart');
		o.onclick = function () {
			return callInitAction('koiddns', 'restart').then(function () {
				ui.addNotification(null, E('p', _('KoidDNS restarted')), 'info');
				window.setTimeout(function () { location.reload(); }, 800);
			}).catch(function (err) {
				ui.addNotification(null, E('p', _('Restart failed: %s').format(err.message || err)), 'error');
			});
		};

		o = s.option(form.Button, '_validate', _('Validate configuration'));
		o.inputstyle = 'apply';
		o.inputtitle = _('Validate');
		o.onclick = function () {
			return fs.exec('/usr/bin/koiddns', ['--config', '/etc/config/koiddns', '--validate']).then(function (res) {
				const out = ((res.stdout || '') + '\n' + (res.stderr || '')).trim();
				ui.addNotification(null, E('p', out || (res.code === 0 ? _('Config is valid') : _('Validation failed'))),
					res.code === 0 ? 'info' : 'error');
			}).catch(function (err) {
				ui.addNotification(null, E('p', err.message || String(err)), 'error');
			});
		};

		return m.render();
	}
});
