'use strict';
'require view';
'require form';
'require uci';

const LINES = [
	['default', _('Default')],
	['telecom', _('China Telecom')],
	['unicom', _('China Unicom')],
	['mobile', _('China Mobile')],
	['oversea', _('Overseas')],
	['edu', _('Education network')],
	['drpeng', _('Dr.Peng')],
	['btvn', _('Broadcasting network')],
	['aliyun', _('Aliyun')],
	['search', _('Search engines')],
	['internal', _('China')]
];

return view.extend({
	load: function () {
		return uci.load('koiddns');
	},

	render: function () {
		let m, s, o;

		m = new form.Map('koiddns', _('Domains'),
			_('Create, edit, or delete DNS records to keep in sync.'));

		s = m.section(form.GridSection, 'domain', _('Domains'));
		s.anonymous = true;
		s.addremove = true;
		s.sortable = true;
		s.nodescriptions = true;
		s.addbtntitle = _('Add domain');

		o = s.option(form.Flag, 'enabled', _('Enable'));
		o.default = '1';
		o.editable = true;

		o = s.option(form.Value, 'sub_domain', _('Subdomain'));
		o.rmempty = false;
		o.placeholder = 'www';

		o = s.option(form.Value, 'primary_domain', _('Primary domain'));
		o.rmempty = false;
		o.placeholder = 'example.com';
		o.datatype = 'hostname';

		o = s.option(form.ListValue, 'provider', _('Provider'));
		o.rmempty = false;
		uci.sections('koiddns', 'provider').forEach(function (sec) {
			const sid = sec['.name'];
			const id = uci.get('koiddns', sid, 'name') || sid;
			const vendor = uci.get('koiddns', sid, 'vendor') || '';
			o.value(id, '%s (%s)'.format(id, vendor || '?'));
		});

		o = s.option(form.ListValue, 'record_type', _('Record type'));
		o.value('A', 'A');
		o.value('AAAA', 'AAAA');
		o.value('CNAME', 'CNAME');
		o.value('MX', 'MX');
		o.value('TXT', 'TXT');
		o.default = 'A';
		o.rmempty = false;

		o = s.option(form.ListValue, 'line', _('Line'));
		LINES.forEach(function (item) {
			o.value(item[0], item[1]);
		});
		o.default = 'default';
		o.rmempty = false;

		o = s.option(form.Value, 'value', _('Record value'),
			_('Leave empty to use the detected public IP.'));
		o.rmempty = true;
		o.modalonly = true;

		o = s.option(form.Value, 'record_id', _('Record ID'),
			_('Optional. Leave empty to resolve or create automatically.'));
		o.rmempty = true;
		o.modalonly = true;

		o = s.option(form.Value, 'priority', _('Priority / weight'));
		o.rmempty = true;
		o.modalonly = true;
		o.placeholder = '10';

		return m.render();
	}
});
