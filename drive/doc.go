// Package drive holds the test drivers of the components: one package per component, named like it, that a user story
// uses to operate that component on a page (webtyp.com/apptest). The component's owner keeps its driver in step with
// its behaviour, so a story never knows how a component opens, where its parts are or what it does with focus: when a
// component changes, its driver changes and no story does. It is the Component Harness pattern (Angular CDK), the
// component-driver pattern (Wix): skill testing.
//
// It is a module of its own so that components never depends on a browser.
package drive
