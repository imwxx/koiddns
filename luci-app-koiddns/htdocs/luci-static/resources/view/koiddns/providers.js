'use strict';
'require view';
'require form';
'require uci';

return view.extend({
	load: function () {
		return uci.load('koiddns');
	},

	render: function () {
		let m, s, o;

		m = new form.Map('koiddns', _('Providers'),
			_('Create, edit, or delete cloud DNS credentials. Each provider needs a unique ID referenced by domains.'));

		s = m.section(form.GridSection, 'provider', _('Providers'));
		s.anonymous = true;
		s.addremove = true;
		s.sortable = true;
		s.nodescriptions = true;
		s.addbtntitle = _('Add provider');

		o = s.option(form.Value, 'name', _('ID'),
			_('Unique id referenced by domain entries (letters, digits, underscore).'));
		o.rmempty = false;
		o.datatype = 'uciname';
		o.validate = function (section_id, value) {
			if (!value)
				return _('Expecting a unique ID');
			const sections = uci.sections('koiddns', 'provider');
			for (let i = 0; i < sections.length; i++) {
				if (sections[i]['.name'] === section_id)
					continue;
				if (uci.get('koiddns', sections[i]['.name'], 'name') === value)
					return _('ID is already used');
			}
			return true;
		};

		o = s.option(form.ListValue, 'vendor', _('Vendor'));
		o.value('aliyun', _('Aliyun'));
		o.value('tencent', _('Tencent Cloud'));
		o.rmempty = false;
		o.default = 'aliyun';

		o = s.option(form.Value, 'access_key_id', _('Access Key ID'));
		o.depends('vendor', 'aliyun');
		o.rmempty = false;
		o.modalonly = true;

		o = s.option(form.Value, 'access_key_secret', _('Access Key Secret'));
		o.depends('vendor', 'aliyun');
		o.password = true;
		o.rmempty = false;
		o.modalonly = true;

		o = s.option(form.Value, 'secret_id', _('Secret ID'));
		o.depends('vendor', 'tencent');
		o.rmempty = false;
		o.modalonly = true;

		o = s.option(form.Value, 'secret_key', _('Secret Key'));
		o.depends('vendor', 'tencent');
		o.password = true;
		o.rmempty = false;
		o.modalonly = true;

		return m.render();
	}
});
