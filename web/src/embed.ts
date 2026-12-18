import './app.css'
import { mount } from 'svelte'
import Embed from './routes/Embed.svelte'

mount(Embed, { target: document.getElementById('app')! })
