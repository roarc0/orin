const key = 'orin:chime-muted';

export function chimeMuted() {
  try { return localStorage.getItem(key)==='1'; } catch { return false; }
}
export function muteChime(muted:boolean) {
  try {
    if (muted) localStorage.setItem(key,'1');
    else localStorage.removeItem(key);
  } catch { /* Storage is optional. */ }
}

/** A short, quiet rising chord. Generated here so no audio file is needed. */
export function chime() {
  try {
    const audio = new AudioContext();
    const notes = [523.25,659.25,783.99];
    notes.forEach((frequency,i) => {
      const start = audio.currentTime + i*0.12;
      const tone = new OscillatorNode(audio,{type:'triangle',frequency});
      const volume = new GainNode(audio,{gain:0});
      volume.gain.setValueAtTime(0,start);
      volume.gain.linearRampToValueAtTime(0.08,start+0.02);
      volume.gain.exponentialRampToValueAtTime(0.0001,start+0.7);
      tone.connect(volume).connect(audio.destination);
      tone.start(start);
      tone.stop(start+0.7);
      if (i===notes.length-1) tone.onended = () => void audio.close();
    });
  } catch { /* The session summary works without sound. */ }
}
