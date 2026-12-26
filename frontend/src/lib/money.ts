const THOUSANDS_SEPARATOR = '.';

/** Groups the digits of a non-negative integer using Chilean thousands separators. */
export function groupDigits(digits: string): string {
	const clean = digits.replace(/\D/g, '').replace(/^0+(?=\d)/, '');
	if (!clean) return '';
	return clean.replace(/\B(?=(\d{3})+(?!\d))/g, THOUSANDS_SEPARATOR);
}

/** Formats a number (or raw digits) as CLP with thousands separators and no decimals, e.g. $1.234. */
export function formatCLP(amount: number): string {
	const value = Number(amount);
	if (!Number.isFinite(value)) return '$0';
	const rounded = Math.round(value);
	const sign = rounded < 0 ? '-' : '';
	return `${sign}$${groupDigits(String(Math.abs(rounded)))}`;
}

/** Formats a number as a plain integer with thousands separators, e.g. 1.234. */
export function formatMiles(amount: number | '' | null | undefined): string {
	if (amount === '' || amount === null || amount === undefined) return '';
	const value = Number(amount);
	if (!Number.isFinite(value)) return '';
	return groupDigits(String(Math.round(value)));
}
