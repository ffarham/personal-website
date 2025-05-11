import React from "react";
import { ContentMolecule } from "../types/content";
import MyContentAtom from "./MyContentAtom";

function MyContentMolecule( props: ContentMolecule ) {
    return (
        <div className="flex flex-col gap-y-2">
            <div hidden={!(props?.heading || props?.subheading)} className="flex flex-col gap-y-1">
                <span hidden={!props?.heading} className="block text-xs md:text-sm font-semibold">{ props.heading }</span>
                <p hidden={!props?.subheading} className="text-xs md:text-sm mb-2">{ props?.subheading }</p>
            </div>
            <div className="flex flex-col gap-y-4">
                {props?.atoms.map((atom, index) => <MyContentAtom key={index} {...atom}/>)}
            </div>
        </div>
    );
};

export default MyContentMolecule;