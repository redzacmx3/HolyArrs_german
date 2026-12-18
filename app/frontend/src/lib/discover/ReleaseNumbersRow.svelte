<script lang="ts">
	// Release numbers row on a show's Library tab: release names count by the
	// show's order, by TMDB's own numbering (only while a chosen episode order
	// is set) or by TVmaze's, which follows TVDB. Files keep the order's
	// numbers either way.
	import { t } from '#lib/core/i18n/i18n.svelte.ts';
	import { type MenuItem } from '#lib/ui/Menu.svelte';
	import SettingRow from '#lib/ui/SettingRow.svelte';
	import SettingPick from '#lib/ui/SettingPick.svelte';

	let { value = '', grouped = false, busy = false, onpick }: { value?: string; grouped?: boolean; busy?: boolean; onpick: (v: string) => void } = $props();

	const words = (v: string) =>
		v === 'tmdb' ? t('discover.titleLibrary.releaseNumbersTmdb') : v === 'tvmaze' ? t('discover.titleLibrary.releaseNumbersTvmaze') : t('discover.titleLibrary.releaseNumbersOrder');
	const menu = $derived<MenuItem[]>((grouped ? ['', 'tmdb', 'tvmaze'] : ['', 'tvmaze']).map((v) => ({ label: words(v), checked: value === v, onselect: () => value !== v && onpick(v) })));
</script>

<SettingRow label={t('discover.titleLibrary.releaseNumbers')} tip={t('discover.titleLibrary.releaseNumbersHint')} tipWrap testid="release-numbers-row">
	<SettingPick label={t('discover.titleLibrary.releaseNumbers')} text={busy ? t('discover.titleLibrary.saving') : words(value)} items={menu} width={240} />
</SettingRow>
