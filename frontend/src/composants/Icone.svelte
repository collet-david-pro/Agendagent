<script lang="ts">
  import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard'
  import Users from '@lucide/svelte/icons/users'
  import CalendarDays from '@lucide/svelte/icons/calendar-days'
  import CalendarRange from '@lucide/svelte/icons/calendar-range'
  import Clock from '@lucide/svelte/icons/clock'
  import ClipboardList from '@lucide/svelte/icons/clipboard-list'
  import Map from '@lucide/svelte/icons/map'
  import Building from '@lucide/svelte/icons/building'
  import Folder from '@lucide/svelte/icons/folder'
  import Printer from '@lucide/svelte/icons/printer'
  import Settings from '@lucide/svelte/icons/settings'
  import Lock from '@lucide/svelte/icons/lock'
  import Search from '@lucide/svelte/icons/search'
  import Moon from '@lucide/svelte/icons/moon'
  import Sun from '@lucide/svelte/icons/sun'
  import Plus from '@lucide/svelte/icons/plus'
  import X from '@lucide/svelte/icons/x'
  import Check from '@lucide/svelte/icons/check'
  import ArrowRight from '@lucide/svelte/icons/arrow-right'
  import ArrowLeft from '@lucide/svelte/icons/arrow-left'
  import ChevronRight from '@lucide/svelte/icons/chevron-right'
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import TriangleAlert from '@lucide/svelte/icons/triangle-alert'
  import UserX from '@lucide/svelte/icons/user-x'
  import Hourglass from '@lucide/svelte/icons/hourglass'
  import FileText from '@lucide/svelte/icons/file-text'
  import Pencil from '@lucide/svelte/icons/pencil'
  import Trash from '@lucide/svelte/icons/trash'
  import Coffee from '@lucide/svelte/icons/coffee'
  import Utensils from '@lucide/svelte/icons/utensils'
  import Wrench from '@lucide/svelte/icons/wrench'
  import BrushCleaning from '@lucide/svelte/icons/brush-cleaning'
  import ConciergeBell from '@lucide/svelte/icons/concierge-bell'
  import MapPin from '@lucide/svelte/icons/map-pin'
  import Shield from '@lucide/svelte/icons/shield'
  import KeyRound from '@lucide/svelte/icons/key-round'
  import Eye from '@lucide/svelte/icons/eye'
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import CalendarPlus from '@lucide/svelte/icons/calendar-plus'
  import CalendarCheck from '@lucide/svelte/icons/calendar-check'
  import Archive from '@lucide/svelte/icons/archive'
  import ArchiveRestore from '@lucide/svelte/icons/archive-restore'
  import Download from '@lucide/svelte/icons/download'
  import Upload from '@lucide/svelte/icons/upload'
  import Info from '@lucide/svelte/icons/info'
  import Bell from '@lucide/svelte/icons/bell'
  import DatabaseBackup from '@lucide/svelte/icons/database-backup'
  import School from '@lucide/svelte/icons/school'
  import Copy from '@lucide/svelte/icons/copy'
  import LogIn from '@lucide/svelte/icons/log-in'
  import Play from '@lucide/svelte/icons/play'
  import Scale from '@lucide/svelte/icons/scale'
  import Save from '@lucide/svelte/icons/save'
  import Briefcase from '@lucide/svelte/icons/briefcase'
  import Truck from '@lucide/svelte/icons/truck'
  import Leaf from '@lucide/svelte/icons/leaf'
  import Hammer from '@lucide/svelte/icons/hammer'
  import Package from '@lucide/svelte/icons/package'
  import Shirt from '@lucide/svelte/icons/shirt'
  import BookOpen from '@lucide/svelte/icons/book-open'

  const icones: Record<string, typeof X> = {
    'layout-dashboard': LayoutDashboard,
    'users': Users,
    'calendar-days': CalendarDays,
    'calendar-range': CalendarRange,
    'clock': Clock,
    'clipboard-list': ClipboardList,
    'map': Map,
    'building': Building,
    'folder': Folder,
    'printer': Printer,
    'settings': Settings,
    'lock': Lock,
    'search': Search,
    'moon': Moon,
    'sun': Sun,
    'plus': Plus,
    'x': X,
    'check': Check,
    'arrow-right': ArrowRight,
    'arrow-left': ArrowLeft,
    'chevron-right': ChevronRight,
    'chevron-left': ChevronLeft,
    'triangle-alert': TriangleAlert,
    'user-x': UserX,
    'hourglass': Hourglass,
    'file-text': FileText,
    'pencil': Pencil,
    'trash': Trash,
    'coffee': Coffee,
    'utensils': Utensils,
    'wrench': Wrench,
    'brush-cleaning': BrushCleaning,
    'concierge-bell': ConciergeBell,
    'map-pin': MapPin,
    'shield': Shield,
    'key-round': KeyRound,
    'eye': Eye,
    'refresh-cw': RefreshCw,
    'calendar-plus': CalendarPlus,
    'calendar-check': CalendarCheck,
    'archive': Archive,
    'archive-restore': ArchiveRestore,
    'download': Download,
    'upload': Upload,
    'info': Info,
    'bell': Bell,
    'database-backup': DatabaseBackup,
    'school': School,
    'copy': Copy,
    'log-in': LogIn,
    'play': Play,
    'scale': Scale,
    'save': Save,
    'briefcase': Briefcase,
    'truck': Truck,
    'leaf': Leaf,
    'hammer': Hammer,
    'package': Package,
    'shirt': Shirt,
    'book-open': BookOpen,
  }

  let { n, taille }: { n: string; taille?: number } = $props()
  const C = $derived(icones[n] ?? Briefcase)
</script>

<C class="i" aria-hidden="true" style={taille ? `font-size:${taille}px` : undefined} />
