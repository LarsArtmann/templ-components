package forms

// comboboxScript is the singleton DOM script behind forms.Combobox. It is
// emitted through utils.ScriptComponent (nonce'd, omit-empty), reads state
// from data attributes and never uses eval or innerHTML. Filtering scores
// through window.tcSearch (utils.SearchMatcherJS) so the search rule matches
// SearchBox and CommandPalette.
const comboboxScript = `(function() {
	if (window.tcComboboxAttached) return;
	window.tcComboboxAttached = true;

	function comboOf(el) {
		return el && el.closest ? el.closest('[data-combobox]') : null;
	}

	function parts(combo) {
		return {
			input: combo.querySelector('[data-combobox-input]'),
			list: combo.querySelector('[data-combobox-list]'),
			hidden: combo.querySelector('[data-combobox-value]'),
			visual: combo.querySelector('[data-combobox-visual]')
		};
	}

	function options(list) {
		return Array.prototype.slice.call(list.querySelectorAll('[data-combobox-option]'));
	}

	function isDisabled(opt) {
		return opt.getAttribute('aria-disabled') === 'true';
	}

	function isHidden(opt) {
		return opt.style.display === 'none';
	}

	function visibleEnabled(list) {
		return options(list).filter(function(opt) {
			return !isHidden(opt) && !isDisabled(opt);
		});
	}

	function clearActive(list, input) {
		options(list).forEach(function(opt) {
			opt.removeAttribute('data-active');
			opt.removeAttribute('data-selected');
			opt.setAttribute('aria-selected', opt.getAttribute('data-combobox-selected') === 'true' ? 'true' : 'false');
		});
		if (input) input.removeAttribute('aria-activedescendant');
	}

	function setActive(list, input, opt) {
		clearActive(list, input);
		if (!opt) return;
		opt.setAttribute('data-active', 'true');
		opt.setAttribute('data-selected', 'true');
		opt.setAttribute('aria-selected', 'true');
		if (input && opt.id) input.setAttribute('aria-activedescendant', opt.id);
		if (opt.scrollIntoView) opt.scrollIntoView({ block: 'nearest' });
	}

	function markSelected(list, value) {
		options(list).forEach(function(opt) {
			var hit = value !== '' && opt.getAttribute('data-combobox-option') === value;
			if (hit) {
				opt.setAttribute('data-combobox-selected', 'true');
				opt.setAttribute('aria-selected', 'true');
			} else {
				opt.removeAttribute('data-combobox-selected');
				opt.setAttribute('aria-selected', 'false');
				opt.removeAttribute('data-active');
				opt.removeAttribute('data-selected');
			}
			var check = opt.querySelector('[data-combobox-check]');
			if (check) check.classList.toggle('hidden', !hit);
		});
	}

	function resetFilter(list) {
		options(list).forEach(function(opt) { opt.style.display = ''; });
		Array.prototype.slice.call(list.children).forEach(function(child) {
			if (child.hasAttribute('data-combobox-group')) child.style.display = '';
		});
		var empty = list.querySelector('[data-combobox-empty]');
		if (empty) empty.classList.add('hidden');
	}

	function syncValidity(input, hidden) {
		if (!input || !input.required || !hidden) return;
		if (hidden.value !== '') {
			input.setCustomValidity('');
			return;
		}
		var committed = input.getAttribute('data-combobox-selected-label') || '';
		if (input.value !== '' && input.value !== committed) {
			input.setCustomValidity('Choose an option from the list.');
		} else {
			input.setCustomValidity('');
		}
	}

	function showList(combo) {
		var p = parts(combo);
		if (!p.list) return;
		p.list.classList.remove('hidden');
		if (p.input) p.input.setAttribute('aria-expanded', 'true');
	}

	function closeList(combo, restore) {
		var p = parts(combo);
		if (!p.list) return;
		p.list.classList.add('hidden');
		if (p.input) {
			p.input.setAttribute('aria-expanded', 'false');
			if (restore) {
				p.input.value = p.input.getAttribute('data-combobox-selected-label') || '';
				resetFilter(p.list);
			}
			clearActive(p.list, p.input);
			syncValidity(p.input, p.hidden);
		}
	}

	function filterList(combo, query) {
		var p = parts(combo);
		if (!p.list) return;
		var q = String(query == null ? '' : query);
		var matcher = window.tcSearch ? window.tcSearch.matches : null;
		var visible = 0;
		options(p.list).forEach(function(opt) {
			var texts = [
				opt.getAttribute('data-combobox-label') || '',
				opt.getAttribute('data-combobox-description') || '',
				opt.getAttribute('data-combobox-keywords') || ''
			];
			var match;
			if (!q) {
				match = true;
			} else if (matcher) {
				match = matcher(q, texts);
			} else {
				match = texts.join(' ').toLowerCase().indexOf(q.toLowerCase()) !== -1;
			}
			opt.style.display = match ? '' : 'none';
			if (match) visible++;
		});
		var children = Array.prototype.slice.call(p.list.children);
		for (var i = 0; i < children.length; i++) {
			if (!children[i].hasAttribute('data-combobox-group')) continue;
			var any = false;
			for (var j = i + 1; j < children.length; j++) {
				if (children[j].hasAttribute('data-combobox-group')) break;
				if (children[j].hasAttribute('data-combobox-option') && children[j].style.display !== 'none') {
					any = true;
					break;
				}
			}
			children[i].style.display = any ? '' : 'none';
		}
		var empty = p.list.querySelector('[data-combobox-empty]');
		if (empty) empty.classList.toggle('hidden', visible > 0);
		clearActive(p.list, p.input);
	}

	function optionForValue(list, value) {
		if (!value) return null;
		var all = options(list);
		for (var i = 0; i < all.length; i++) {
			if (all[i].getAttribute('data-combobox-option') === value) return all[i];
		}
		return null;
	}

	function setVisual(combo, opt) {
		var p = parts(combo);
		if (!p.visual) return;
		p.visual.textContent = '';
		if (!opt) return;
		var media = opt.querySelector('[data-combobox-media]');
		if (media) p.visual.appendChild(media.cloneNode(true));
	}

	function selectOption(combo, opt) {
		var p = parts(combo);
		if (!p.input || !p.hidden || !opt || isDisabled(opt)) return;
		var value = opt.getAttribute('data-combobox-option') || '';
		var label = opt.getAttribute('data-combobox-label') || '';
		p.hidden.value = value;
		p.input.value = label;
		p.input.setAttribute('data-combobox-selected-label', label);
		p.input.setCustomValidity('');
		markSelected(p.list, value);
		setVisual(combo, opt);
		closeList(combo, false);
		if (typeof Event === 'function') {
			p.hidden.dispatchEvent(new Event('change', { bubbles: true }));
		}
	}

	document.addEventListener('input', function(e) {
		var input = e.target.closest ? e.target.closest('[data-combobox-input]') : null;
		if (!input) return;
		var combo = comboOf(input);
		if (!combo) return;
		filterList(combo, input.value);
		showList(combo);
		syncValidity(input, parts(combo).hidden);
	});

	document.addEventListener('mousedown', function(e) {
		if (e.target.closest && e.target.closest('[data-combobox-option]')) e.preventDefault();
	});

	document.addEventListener('click', function(e) {
		var opt = e.target.closest ? e.target.closest('[data-combobox-option]') : null;
		if (opt) {
			var combo = comboOf(opt);
			if (combo) selectOption(combo, opt);
			return;
		}
		document.querySelectorAll('[data-combobox]').forEach(function(c) {
			var p = parts(c);
			if (p.list && p.input && !p.list.classList.contains('hidden') && !c.contains(e.target)) {
				closeList(c, true);
			}
		});
	});

	document.addEventListener('focusin', function(e) {
		var input = e.target.closest ? e.target.closest('[data-combobox-input]') : null;
		if (!input || input.disabled) return;
		var combo = comboOf(input);
		if (!combo) return;
		var p = parts(combo);
		if (!p.list) return;
		resetFilter(p.list);
		showList(combo);
		setActive(p.list, input, optionForValue(p.list, p.hidden ? p.hidden.value : ''));
	});

	document.addEventListener('focusout', function(e) {
		var input = e.target.closest ? e.target.closest('[data-combobox-input]') : null;
		if (!input) return;
		var combo = comboOf(input);
		if (!combo) return;
		if (e.relatedTarget && combo.contains(e.relatedTarget)) return;
		closeList(combo, true);
	});

	document.addEventListener('keydown', function(e) {
		var input = e.target.closest ? e.target.closest('[data-combobox-input]') : null;
		if (!input) return;
		// IME composition (CJK, Indic, dead keys): Enter commits the
		// composition, it does not pick an option.
		if (e.isComposing || e.keyCode === 229) return;
		var combo = comboOf(input);
		if (!combo) return;
		var p = parts(combo);
		if (!p.list) return;
		var opts = visibleEnabled(p.list);
		var activeIdx = -1;
		opts.forEach(function(opt, i) {
			if (opt.getAttribute('data-active') === 'true') activeIdx = i;
		});
		function move(nextIdx) {
			if (opts.length === 0) return;
			if (nextIdx < 0) nextIdx = 0;
			if (nextIdx >= opts.length) nextIdx = opts.length - 1;
			showList(combo);
			setActive(p.list, input, opts[nextIdx]);
		}
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			if (p.list.classList.contains('hidden')) showList(combo);
			move(activeIdx < 0 ? 0 : activeIdx + 1);
			return;
		}
		if (e.key === 'ArrowUp') {
			e.preventDefault();
			if (p.list.classList.contains('hidden')) showList(combo);
			move(activeIdx < 0 ? opts.length - 1 : activeIdx - 1);
			return;
		}
		if (e.key === 'Home' && activeIdx >= 0) {
			e.preventDefault();
			move(0);
			return;
		}
		if (e.key === 'End' && activeIdx >= 0) {
			e.preventDefault();
			move(opts.length - 1);
			return;
		}
		if (e.key === 'PageDown') {
			e.preventDefault();
			move(activeIdx < 0 ? 0 : activeIdx + 10);
			return;
		}
		if (e.key === 'PageUp') {
			e.preventDefault();
			move(activeIdx < 0 ? 0 : activeIdx - 10);
			return;
		}
		if (e.key === 'Escape') {
			e.preventDefault();
			closeList(combo, true);
			return;
		}
		if (e.key === 'Tab') {
			closeList(combo, true);
			return;
		}
		if (e.key === 'Enter') {
			if (activeIdx >= 0) {
				e.preventDefault();
				selectOption(combo, opts[activeIdx]);
				return;
			}
			var committed = input.getAttribute('data-combobox-selected-label') || '';
			if (input.value !== committed) {
				e.preventDefault();
				if (opts.length === 1) selectOption(combo, opts[0]);
			}
		}
	});
})();`
