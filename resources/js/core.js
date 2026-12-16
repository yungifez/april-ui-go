import factories from './components.js';
import { component, components, extend, register, replace, resolve } from './registry.js';
Object.entries(factories).forEach(([name, factory]) => component(name, factory));
export function registerApril(Alpine) { register(Alpine); return Alpine; }
export { component, components, extend, replace, resolve };
