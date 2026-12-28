/* The client half of components.Editor, registered with arandu.ui.define. It
 * runs on the element the component draws and nowhere else.
 *
 * The text stays in the textarea: a command rewrites the selection and says so
 * with an input event, and the preview is asked of the server when its tab is
 * opened. The toolbar and the tabs are drawn hidden, because without this file
 * they would answer nothing.
 *
 * The component writes the tag that loads this file once per editor. The second
 * run finds the marker and does nothing.
 */
(function () {
	'use strict';

	var arandu = window.arandu;
	if (!arandu || !arandu.ui || arandu.markdownEditor) return;
	arandu.markdownEditor = true;

	/* replace writes text over a range of the box, through the browser's own
	 * editing command so that undo still works, and selects what the person
	 * types over next. */
	function replace(input, from, to, text, start, end) {
		input.focus();
		input.setSelectionRange(from, to);
		if (!document.execCommand || !document.execCommand('insertText', false, text)) {
			input.setRangeText(text, from, to, 'end');
			input.dispatchEvent(new Event('input', { bubbles: true }));
		}
		input.setSelectionRange(start, end);
	}

	/* wrap puts a mark on both sides of the selection, or takes it off when it
	 * is already there. */
	function wrap(input, mark, sample) {
		var from = input.selectionStart, to = input.selectionEnd, value = input.value, size = mark.length;
		/* Markdown reads no emphasis with a space inside the mark. */
		while (from < to && /\s/.test(value.charAt(from))) from++;
		while (to > from && /\s/.test(value.charAt(to - 1))) to--;
		var text = value.slice(from, to);
		if (text && value.slice(from - size, from) === mark && value.slice(to, to + size) === mark &&
			value.charAt(from - size - 1) !== mark.charAt(0)) {
			replace(input, from - size, to + size, text, from - size, to - size);
			return;
		}
		text = text || sample;
		replace(input, from, to, mark + text + mark, from + size, from + size + text.length);
	}

	/* prefix starts every selected line with a mark, or takes the marks off when
	 * every line has one. A block needs a blank line before it. */
	function prefix(input, pattern, mark) {
		var value = input.value;
		var from = value.lastIndexOf('\n', input.selectionStart - 1) + 1;
		var last = input.selectionEnd;
		if (last > input.selectionStart && value.charAt(last - 1) === '\n') last--;
		var to = value.indexOf('\n', last);
		if (to < 0) to = value.length;

		var lines = value.slice(from, to).split('\n');
		var marked = lines.every(function (line) { return pattern.test(line); });
		var text = lines.map(function (line, at) {
			return marked ? line.replace(pattern, '') : mark(at) + line;
		}).join('\n');
		if (!marked && from > 0) {
			var before = value.slice(value.lastIndexOf('\n', from - 2) + 1, from - 1);
			if (before.trim() !== '' && !pattern.test(before)) text = '\n' + text;
		}
		var end = from + text.length;
		replace(input, from, to, text, lines.length > 1 ? from : end, end);
	}

	function link(input, sample) {
		var from = input.selectionStart, to = input.selectionEnd;
		var text = input.value.slice(from, to);
		if (/^https?:\/\/\S+$/.test(text)) {
			replace(input, from, to, '[' + sample + '](' + text + ')', from + 1, from + 1 + sample.length);
			return;
		}
		text = text || sample;
		var address = from + text.length + 3;
		replace(input, from, to, '[' + text + '](https://)', address, address + 8);
	}

	var commands = {
		bold: function (input, sample) { wrap(input, '**', sample); },
		italic: function (input, sample) { wrap(input, '_', sample); },
		bullets: function (input) { prefix(input, /^[-*+] /, function () { return '- '; }); },
		numbers: function (input) { prefix(input, /^\d+[.)] /, function (at) { return (at + 1) + '. '; }); },
		quote: function (input) { prefix(input, /^> ?/, function () { return '> '; }); },
		link: link,
	};

	/* The controls are drawn hidden, and a swap that morphs the editor draws
	 * them hidden again. */
	function reveal(root) {
		root.querySelectorAll('[role="toolbar"], [role="tablist"]').forEach(function (element) {
			element.removeAttribute('hidden');
		});
	}

	arandu.ui.define('markdown-editor', {
		mounted: function (ctx) {
			var root = ctx.element;
			var props = ctx.props || {};
			var input = root.querySelector('[data-part="input"]');
			if (!input) return;
			reveal(root);

			ctx.press = function (event) {
				var control = event.target.closest('[role="toolbar"] [data-part="control"]');
				if (!control) return;
				var controls = control.closest('[role="toolbar"]').querySelectorAll('[data-part="control"]');
				var name = (props.commands || [])[Array.prototype.indexOf.call(controls, control)];
				if (Object.prototype.hasOwnProperty.call(commands, name)) commands[name](input, props.sample || '');
			};
			root.addEventListener('click', ctx.press);

			var content = root.querySelector('[data-part="content"]');
			if (!content) return;

			var say = function (text) {
				var line = document.createElement('p');
				line.textContent = text || '';
				content.replaceChildren(line);
			};
			ctx.content = content;
			/* The region sits inside the form, and a request made there carries
			 * the whole form, files included. The preview needs the text. */
			ctx.narrow = function (event) {
				var body = new FormData();
				body.set(props.field, input.value);
				event.detail.ctx.request.body = body;
			};
			ctx.failed = function () { say(props.failed); };
			content.addEventListener('ypy:config:request', ctx.narrow);
			content.addEventListener('ypy:response:error', ctx.failed);
			content.addEventListener('ypy:error', ctx.failed);

			var panel = content.closest('[role="tabpanel"]');
			ctx.watch = new MutationObserver(function () {
				if (panel.hidden) return;
				if (input.value.trim() === '') {
					say(props.empty);
					return;
				}
				content.dispatchEvent(new Event('preview'));
			});
			ctx.watch.observe(panel, { attributes: true, attributeFilter: ['hidden'] });
		},
		updated: function (ctx) { reveal(ctx.element); },
		destroyed: function (ctx) {
			ctx.element.removeEventListener('click', ctx.press);
			if (!ctx.content) return;
			ctx.watch.disconnect();
			ctx.content.removeEventListener('ypy:config:request', ctx.narrow);
			ctx.content.removeEventListener('ypy:response:error', ctx.failed);
			ctx.content.removeEventListener('ypy:error', ctx.failed);
		},
	});
})();
