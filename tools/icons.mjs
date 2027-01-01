// Optional artwork rebuild. Run from the project root with Node, Inkscape and ImageMagick 6.
import {execFileSync} from 'node:child_process'
import {readFileSync, writeFileSync} from 'node:fs'

const base = readFileSync('assets/orbit.svg','utf8')
// Each row has a ring, signature dot and status accent.
const themes = {
  dark: ['#dce5ef', '#00dfc5', '#ffbd57'],
  light: ['#25324a', '#009e91', '#a74600'],
  teal: ['#00bba9', '#00bba9', '#e79000']
}
const states = ['monitoring', 'active', 'paused', 'unavailable']

function traySVG(size, [ring, dot, warning], state) {
  const small = size <= 20
  const path = small
    ? 'M35 2 C16 -1 2 13 2 32 A30 30 0 0 0 32 62 C55 62 69 38 57 20 C60 37 49 50 32 50 A18 18 0 0 1 32 14 Z'
    : 'M37 2 C17 -1 2 13 2 32 A30 30 0 0 0 32 62 C55 62 69 38 56 19 C61 37 47 51 32 51 A19 19 0 0 1 32 13 Z'
  const marks = {
    monitoring: '',
    active: `<path d="M20 39 Q28 39 34 27 A7 7 0 1 1 42 36 Q32 43 20 39" fill="${dot}"/>`,
    paused: `<path d="M22 21h8v22h-8z M36 21h8v22h-8z" fill="${ring}"/>`,
    unavailable: `<path d="M28 19h9l-1 16h-7z M29 38h7v7h-7z" fill="${warning}"/>`
  }
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
    <path fill="${ring}" d="${path}"/>
    <circle fill="${dot}" cx="48" cy="9" r="${small ? 8 : 7}"/>
    ${marks[state]}</svg>`
}

// ICO entries point to full PNG images, including transparency.
function makeIcon(name, source) {
  const sizes = [16,20,24,32,48,64]
  if (name === 'orbit') sizes.push(128,256)
  const header = Buffer.alloc(6 + sizes.length * 16)
  header.writeUInt16LE(1,2)
  header.writeUInt16LE(sizes.length,4)
  let offset = header.length
  const frames = sizes.map((size,i) => {
    const input = source(size)
    const rendered = execFileSync('inkscape',['--pipe','--export-type=png','--export-width='+size,'--export-filename=-'],{input})
    // Clear invisible RGB values so resampling cannot introduce a white fringe.
    const png = execFileSync('convert', ['png:-','-background','black','-alpha','background','-strip','png32:-'], {input: rendered})
    const p = 6 + i * 16
    header[p] = header[p+1] = size % 256
    header.writeUInt16LE(1,p+4)
    header.writeUInt16LE(32,p+6)
    header.writeUInt32LE(png.length,p+8)
    header.writeUInt32LE(offset,p+12)
    offset += png.length
    return png
  })
  writeFileSync('assets/icons/'+name+'.ico',Buffer.concat([header,...frames]))
}

// Give small file icons a wider ring and a larger, separate satellite.
makeIcon('orbit', size => size <= 32 ? traySVG(size, ['#00a99c', '#00c8b2'], 'monitoring') : base)

for (const [theme, palette] of Object.entries(themes)) {
  for (const state of states) {
    const name = theme === 'teal' ? state : `${theme}-${state}`
    makeIcon(name, size => traySVG(size, palette, state))
  }
}
