import pkg from '../package.json' with {type:'json'}

// npm 版本的月、日不能有前導零，顯示時還原成 GitHub 的日期與流水號。
const [major,month,dayCode]=pkg.version.split('.')
export const releaseTag='v'+major+'.'+month.padStart(2,'0')+'.'+dayCode.padStart(5,'0')
