export interface BeanColors {
	bg: string;
	text: string;
	ring: string;
}

const palette: Record<string, BeanColors> = {
	'Blue Bean': { bg: '#2563eb', text: '#eff6ff', ring: '#bfdbfe' },
	'Chili Bean': { bg: '#dc2626', text: '#fef2f2', ring: '#fecaca' },
	'Stink Bean': { bg: '#4d7c0f', text: '#f7fee7', ring: '#d9f99d' },
	'Green Bean': { bg: '#16a34a', text: '#f0fdf4', ring: '#bbf7d0' },
	'Soy Bean': { bg: '#ca8a04', text: '#fefce8', ring: '#fef08a' },
	'Black-eyed Bean': { bg: '#57534e', text: '#fafaf9', ring: '#e7e5e4' },
	'Red Bean': { bg: '#b91c1c', text: '#fef2f2', ring: '#fecaca' },
	'Garden Bean': { bg: '#15803d', text: '#f0fdf4', ring: '#bbf7d0' },
	'Coffee Bean': { bg: '#78350f', text: '#fef3c7', ring: '#fcd34d' },
	'Wax Bean': { bg: '#eab308', text: '#422006', ring: '#fef08a' },
	'Cocoa Bean': { bg: '#7c2d12', text: '#fff7ed', ring: '#fed7aa' }
};

export function beanColors(name: string | null): BeanColors {
	if (name && palette[name]) {
		return palette[name];
	}
	return { bg: '#b45309', text: '#fffbeb', ring: '#fde68a' };
}
