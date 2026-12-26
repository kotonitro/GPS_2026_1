<script lang="ts">
	import { formatMiles, groupDigits } from '$lib/money';

	interface Props {
		value?: number | '';
		id?: string;
		class?: string;
		placeholder?: string;
		disabled?: boolean;
		required?: boolean;
		autofocus?: boolean;
		maxDigits?: number;
		selectOnFocus?: boolean;
		ariaLabel?: string;
	}

	let {
		value = $bindable<number | ''>(''),
		id,
		class: className = '',
		placeholder = '0',
		disabled = false,
		required = false,
		autofocus = false,
		maxDigits = 12,
		selectOnFocus = true,
		ariaLabel
	}: Props = $props();

	let input = $state<HTMLInputElement>();
	let displayValue = $derived(formatMiles(value));

	$effect(() => {
		if (autofocus && input && !disabled) input.focus();
	});

	function caretPositionAfterDigits(formatted: string, digitCount: number): number {
		if (digitCount <= 0) return 0;
		let seen = 0;
		for (let i = 0; i < formatted.length; i++) {
			if (/\d/.test(formatted[i])) seen++;
			if (seen === digitCount) return i + 1;
		}
		return formatted.length;
	}

	function applyDigits(rawDigits: string, caretDigitCount: number, el: HTMLInputElement) {
		const digits = rawDigits.replace(/\D/g, '').slice(0, maxDigits);
		const normalized = digits.replace(/^0+(?=\d)/, '');
		const formatted = groupDigits(normalized);
		const clampedCaret = Math.min(caretDigitCount, normalized.length);

		el.value = formatted;
		value = normalized ? Number(normalized) : '';

		const pos = caretPositionAfterDigits(formatted, clampedCaret);
		if (document.activeElement === el) {
			el.setSelectionRange(pos, pos);
		}
	}

	function handleInput(e: Event & { currentTarget: HTMLInputElement }) {
		const el = e.currentTarget;
		const raw = el.value;
		const caret = el.selectionStart ?? raw.length;
		const digitsBeforeCaret = raw.slice(0, caret).replace(/\D/g, '').length;
		applyDigits(raw, digitsBeforeCaret, el);
	}

	function handleKeydown(e: KeyboardEvent & { currentTarget: HTMLInputElement }) {
		if (e.key !== 'Backspace' && e.key !== 'Delete') return;
		if (e.ctrlKey || e.metaKey || e.altKey) return;

		const el = e.currentTarget;
		const start = el.selectionStart ?? 0;
		const end = el.selectionEnd ?? 0;
		if (start !== end) return;

		const val = el.value;
		const digits = val.replace(/\D/g, '');

		if (e.key === 'Backspace' && start > 0 && val[start - 1] === '.') {
			e.preventDefault();
			const digitsBefore = val.slice(0, start - 1).replace(/\D/g, '').length;
			if (digitsBefore === 0) return;
			applyDigits(
				digits.slice(0, digitsBefore - 1) + digits.slice(digitsBefore),
				digitsBefore - 1,
				el
			);
		} else if (e.key === 'Delete' && start < val.length && val[start] === '.') {
			e.preventDefault();
			const digitsBefore = val.slice(0, start).replace(/\D/g, '').length;
			if (digitsBefore >= digits.length) return;
			applyDigits(digits.slice(0, digitsBefore) + digits.slice(digitsBefore + 1), digitsBefore, el);
		}
	}

	function handleFocus(e: FocusEvent & { currentTarget: HTMLInputElement }) {
		if (!selectOnFocus) return;
		const el = e.currentTarget;
		// Defer so a mouse click does not collapse the selection on mouseup.
		setTimeout(() => {
			if (document.activeElement === el) el.select();
		}, 0);
	}
</script>

<input
	bind:this={input}
	{id}
	type="text"
	inputmode="numeric"
	autocomplete="off"
	spellcheck="false"
	{placeholder}
	value={displayValue}
	{disabled}
	{required}
	aria-label={ariaLabel}
	class="tabular-nums {className}"
	oninput={handleInput}
	onkeydown={handleKeydown}
	onfocus={handleFocus}
/>
